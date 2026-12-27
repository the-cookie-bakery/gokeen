package arena

import (
	"errors"
	"time"

	engcamera "gokeen/engine/camera"
	"gokeen/engine/fx"
	maths "gokeen/engine/mathematics"
	"gokeen/engine/physics"
	"gokeen/engine/platforms/sdl2"
	"gokeen/engine/renderers/vulkan"
	"gokeen/engine/runtime"
	"gokeen/engine/ui"
	"gokeen/game/netplay"
	arenaPres "gokeen/game/presentation/arena"
	gamehud "gokeen/game/presentation/hud"
	gameui "gokeen/game/presentation/ui"
	"gokeen/game/presentation/viewmodel"
	"gokeen/game/session"
	"gokeen/levels"
)

// arenaLevelSession implements runtime.Scene for solo, host, and playtest
// arena levels. Step owns authoritative simulation; Render owns all
// presentation, FX, camera, and UI work.
type arenaLevelSession struct {
	host             Host
	level            *levels.Level
	hostNet          *netplay.Host
	sim              *session.Session
	world            *physics.Mesh
	mechVisuals      *arenaPres.Mechanics
	visuals          []*arenaPres.Visual
	localVisual      *arenaPres.Visual
	gunInst          *vulkan.MeshInstance
	tracers          []arenaPres.Tracer
	hud              gamehud.State
	human            *session.Actor
	localID          session.ActorID
	scales           arenaPres.Scales
	camera           *arenaPres.CameraRig
	kindLookup       func(session.ActorID) session.ActorKind
	actorLookup      func(session.ActorID) *session.Actor
	fxSys            *fx.System
	vm               *viewmodel.State
	audio            *arenaPres.Audio
	keys             map[int]bool
	mouse            map[int]bool
	lastGrounded     bool
	lastFallSpeed    float32
	moteTimer        float32
	pendingNetEvents []session.Event
	batch            ui.Batch
	paused           bool
	pauseSelection   int
	pauseInput       gameui.Input
	next             string
	quit             bool
	loop             *runtime.Runtime
	toggle_requested bool
	external_driver  bool
	levelCompleted   bool
}

// Name identifies the arena level scene.
func (s *arenaLevelSession) Name() string {
	return "arena"
}

// Enter prepares the arena window title and mouse capture.
func (s *arenaLevelSession) Enter(runtime_loop *runtime.Runtime) error {
	s.loop = runtime_loop
	s.host.Window().SetTitle("GoKeen Arena")
	s.host.Window().CaptureMouse()
	return nil
}

// Exit stops arena ambience.
func (s *arenaLevelSession) Exit() error {
	s.audio.StopArenaAmbience()
	return nil
}

// Step runs one fixed authoritative simulation tick.
func (s *arenaLevelSession) Step(dt float32) error {
	if s.paused {
		return nil
	}
	g := s.host
	s.human = s.sim.ActorByOwner(0)
	cmd := session.Command{
		Yaw: s.hud.ViewYaw, Pitch: s.hud.ViewPitch,
		Jump:   s.keys[int(' ')],
		Fire:   s.keys[int('f')] || s.mouse[1],
		Reload: s.keys[int('r')],
	}
	if s.keys[int('w')] || s.keys[1073741906] {
		cmd.Forward = 1
	}
	if s.keys[int('s')] || s.keys[1073741905] {
		cmd.Forward = -1
	}
	if s.keys[int('a')] || s.keys[1073741904] {
		cmd.Strafe = -1
	}
	if s.keys[int('d')] || s.keys[1073741903] {
		cmd.Strafe = 1
	}
	if s.hostNet != nil {
		s.hostNet.ApplyRemoteInputs(s.sim)
	}
	if s.human != nil && s.human.Alive {
		s.sim.SetCommand(0, cmd)
	} else {
		s.sim.SetCommand(0, session.Command{})
	}
	events := s.sim.Step(dt)
	for _, ev := range events {
		if g.Campaign() != nil && g.InPlaytest() == false && s.level.EffectiveMode() == levels.ModeCampaign &&
			ev.Type == session.EventKill && s.human != nil && ev.Target == s.human.ID {
			g.Campaign().LoseLife()
			_ = g.Campaign().Save()
			if g.Campaign().Snapshot().Lives <= 0 {
				g.SetLastMenuMessage("CAMPAIGN FAILED - NO LIVES REMAINING")
				s.next = ""
				s.quit = true
				s.stopLoop()
			}
		}
		if ev.Actor == s.localID && ev.Type == session.EventShot {
			s.vm.Kick()
		}
		if ev.Actor == s.localID && ev.Type == session.EventRespawn {
			s.vm.Reset()
		}
		for _, v := range s.visuals {
			v.HandleEvent(ev, s.localID)
		}
	}
	arenaPres.HandleEvents(events, &s.hud, s.tracers, s.human)
	s.audio.HandleEvents(events, s.localID, 0, s.kindLookup)
	arenaPres.HandleFX(s.fxSys, s.world, events, s.localID, s.kindLookup, g.Settings().Gore)
	for _, request := range s.sim.TakeCameraRequests() {
		s.camera.Controller.ApplyRequest(request)
		s.syncLocalCameraVisibility()
	}
	if tr := s.sim.TakeTransition(); tr != nil && s.hostNet == nil {
		s.audio.StopArenaAmbience()
		s.finishTransition(tr)
		return nil
	}
	if s.hostNet != nil {
		s.pendingNetEvents = append(s.pendingNetEvents, events...)
		if len(s.pendingNetEvents) > 12 {
			s.pendingNetEvents = append([]session.Event(nil), s.pendingNetEvents[len(s.pendingNetEvents)-12:]...)
		}
		if s.sim.Tick()%2 == 0 {
			s.hostNet.BroadcastSnapshot(s.sim, s.pendingNetEvents)
			s.pendingNetEvents = s.pendingNetEvents[:0]
		}
	}
	return nil
}

// Render updates presentation state and draws the arena frame.
func (s *arenaLevelSession) Render(alpha float32, dt float32) error {
	_ = alpha
	if dt > 0.1 {
		dt = 0.1
	}
	if s.paused {
		return s.renderPaused(dt)
	}
	g := s.host
	s.fxSys.Update(dt)
	s.fxSys.UpdateBlood(dt, s.world)
	arenaPres.ApplyFXLights(g.Renderer(), s.fxSys)
	s.human = s.sim.ActorByOwner(0)
	if s.human != nil && s.human.Alive {
		if s.human.Grounded && s.lastGrounded == false && s.lastFallSpeed < -3.5 {
			strength := clamp01f((-s.lastFallSpeed - 3.5) / 9.0)
			s.fxSys.LandingDust(s.human.Position, [4]float32{}, strength)
			s.vm.OnLand(strength)
		}
		s.lastGrounded = s.human.Grounded
		s.lastFallSpeed = s.human.Velocity.Y
	} else {
		s.lastGrounded = false
		s.lastFallSpeed = 0
	}
	s.moteTimer -= dt
	if s.moteTimer <= 0 && s.human != nil {
		s.moteTimer = 0.16
		s.fxSys.SpawnMote(s.human.Position.Add(maths.V3(0, 1.4, 0)), 4.2, [4]float32{0.62, 0.74, 0.9, 0.16})
	}
	s.vm.Update(dt, arenaPres.ViewmodelInput(s.human, &s.hud))
	s.fxSys.ClearBlobShadows()
	for _, v := range s.visuals {
		arenaPres.UpdateVisual(v, s.scales, s.level, dt, s.actorLookup)
		if v.TakeExplosion() {
			arenaPres.SpawnAlienExplosion(s.fxSys, s.world, v.ActorRef(), g.Settings().Gore)
		}
		if !v.IsPortalOnly() {
			arenaPres.AddActorBlobShadow(g.Renderer(), s.fxSys, s.world, v.ActorRef())
		}
	}
	s.updateFeedbackTimers(dt)
	w, h := g.Renderer().Extent()
	s.batch.Reset(float32(w), float32(h))
	if s.human != nil {
		s.camera.UpdateTargets(s.human, s.hud.ViewYaw, s.hud.ViewPitch)
	}
	cameraState := s.camera.Controller.Sample(dt)
	if s.human != nil && w > 0 && h > 0 {
		eye := cameraState.Eye
		aim := cameraState.Forward()
		up := cameraState.Up
		right := aim.Cross(up).Normalize()
		if right.LengthSquared() < 1e-6 {
			right = maths.V3(1, 0, 0)
		}
		vp := cameraState.ViewProjection(float32(w) / float32(h))
		g.Renderer().SetCamera(vp, eye)
		g.Renderer().SetClipPlanes(cameraState.Projection.Near, cameraState.Projection.Far)
		g.Renderer().SetScreenFX(arenaPres.ScreenFX(&s.hud, s.human, vp))
		s.audio.UpdateAudioListener(eye, aim)
		camUp := up
		if camUp.LengthSquared() < 1e-6 {
			camUp = maths.V3(0, 1, 0)
		}
		s.fxSys.Build(eye, right, camUp)
		s.fxSys.BuildBlood(eye, right, camUp)
		g.Renderer().SetFX(s.fxSys.Additive, s.fxSys.Alpha)
		g.Renderer().SetBlood(s.fxSys.Blood)
		arenaPres.UpdateMechanics(g.Renderer(), s.sim.Elevators(), s.sim.Doors(), eye, aim, camUp, w, h, s.mechVisuals, s.fxSys)
		if s.human.Alive && s.camera.Controller.Mode() != engcamera.ModeThirdPerson {
			s.gunInst.SetTransform(s.vm.Transform(eye, aim, right, camUp))
		} else {
			s.gunInst.SetTransform(maths.M4Scale(maths.Vec3{}))
		}
	} else {
		s.gunInst.SetTransform(maths.M4Scale(maths.Vec3{}))
		g.Renderer().SetFX(nil, nil)
		g.Renderer().SetBlood(nil)
		g.Renderer().SetPortalFrame(vulkan.PortalFrame{}, nil)
	}
	gamehud.DrawArenaHUD(&s.batch, float32(w), float32(h), s.sim.Score(session.TeamKeen), s.sim.Score(session.TeamAlien), s.sim.Winner(), s.human, s.hud)
	gamehud.DrawObjectives(&s.batch, float32(w), float32(h), s.sim.Objectives())
	g.Renderer().SetUI(s.batch.Vertices)
	s.checkFrameLimit()
	return nil
}

// updateFeedbackTimers advances HUD and tracer lifetimes using frame dt.
func (s *arenaLevelSession) updateFeedbackTimers(dt float32) {
	arenaPres.DecayHUD(&s.hud, dt, s.human)
	arenaPres.DecayTracers(s.tracers, dt)
	arenaPres.DrawTracers(s.tracers)
}

// renderPaused draws the paused overlay without advancing simulation.
func (s *arenaLevelSession) renderPaused(dt float32) error {
	_ = dt
	g := s.host
	pEye := s.level.Spawn.Position.Vector().Add(maths.V3(0, 2.75, 0))
	pAim := session.AimDirection(s.hud.ViewYaw, s.hud.ViewPitch)
	if s.human != nil {
		pEye = s.human.Eye()
	}
	pRight := pAim.Cross(maths.V3(0, 1, 0)).Normalize()
	if pRight.LengthSquared() < 1e-6 {
		pRight = maths.V3(1, 0, 0)
	}
	pUp := pRight.Cross(pAim).Normalize()
	s.fxSys.Build(pEye, pRight, pUp)
	s.fxSys.BuildBlood(pEye, pRight, pUp)
	g.Renderer().SetFX(s.fxSys.Additive, s.fxSys.Alpha)
	g.Renderer().SetBlood(s.fxSys.Blood)
	pw, ph := float32(s.pauseInput.Width), float32(s.pauseInput.Height)
	s.batch.Reset(pw, ph)
	gamehud.DrawArenaHUD(&s.batch, pw, ph, s.sim.Score(session.TeamKeen), s.sim.Score(session.TeamAlien), s.sim.Winner(), s.human, s.hud)
	gamehud.DrawObjectives(&s.batch, pw, ph, s.sim.Objectives())
	pauseSubtitle := "SOLO PRACTICE - SIMULATION STOPPED"
	if s.hostNet != nil {
		pauseSubtitle = "HOSTING LAN GAME - PAUSED FOR ALL PLAYERS"
	}
	gamehud.DrawPauseOverlay(&s.batch, pw, ph, s.pauseSelection, s.pauseInput.MouseX, s.pauseInput.MouseY, pauseSubtitle)
	g.Renderer().SetUI(s.batch.Vertices)
	s.checkFrameLimit()
	return nil
}

// finishTransition stores the level-transition result and stops the runtime.
// stopLoop stops the active runtime when owned by a loop.
func (s *arenaLevelSession) stopLoop() {
	if s != nil && s.loop != nil {

		s.loop.Stop()
	}
}

func (s *arenaLevelSession) finishTransition(tr *session.Transition) {
	g := s.host
	s.levelCompleted = true
	if tr.Done {
		if g.InPlaytest() {
			s.next = MenuSentinel
			s.quit = false
		} else if g.MenuMode() {
			g.SetLastMenuMessage("Level complete")
			s.next = MenuSentinel
			s.quit = false
		} else {
			s.next = ""
			s.quit = true
		}
		s.stopLoop()
		return
	}
	if g.InPlaytest() {
		g.SetLastMenuMessage("Playtest reached door to " + tr.Level)
		s.next = MenuSentinel
		s.quit = false
		s.stopLoop()
		return
	}
	g.SetPendingSpawn(tr.Spawn)
	s.next = tr.Level
	s.quit = false
	s.stopLoop()
}

// syncLocalCameraVisibility updates local portal-only rendering after a camera
// mode change.
func (s *arenaLevelSession) syncLocalCameraVisibility() {
	portal_only := s.camera.Mode() != engcamera.ModeThirdPerson
	if s.localVisual != nil {
		s.localVisual.SetPortalOnly(portal_only)
	}
}

// checkFrameLimit advances the application frame counter and requests shutdown
// when the configured smoke-test frame budget is reached.
func (s *arenaLevelSession) checkFrameLimit() {
	if s.external_driver == true {
		return
	}
	if s.host.AdvanceFrame() {
		s.next = ""
		s.quit = true
		s.runtimeStop()
	}
}

func pauseButtonRect(w, h float32, index int) gameui.Rect {
	r := gamehud.PauseButtonRect(w, h, index)
	return gameui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}
}

func clamp(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clamp01f(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// runtimeStop stops the active runtime.
func (s *arenaLevelSession) runtimeStop() {
	if s.loop != nil {
		s.stopLoop()
	}
}

// arenaDriver adapts SDL input and Vulkan presentation to runtime.Driver.
type arenaDriver struct {
	session *arenaLevelSession
}

// Poll processes pause/UI or gameplay SDL input before the runtime steps.
func (d *arenaDriver) Poll() (bool, error) {
	s := d.session
	g := s.host
	select {
	case <-g.Signals():
		g.Window().ReleaseMouse()
		g.Window().SetCursorVisible(true)
		s.quit = true
		return true, nil
	default:
	}
	if s.paused {
		return d.pollPaused()
	}
	for {
		event, ok := g.Window().Poll()
		if ok == false {
			break
		}
		switch event.Type {
		case sdl2.EventQuit:
			g.Window().ReleaseMouse()
			g.Window().SetCursorVisible(true)
			s.quit = true
			return true, nil
		case sdl2.EventKey:
			s.keys[event.Key] = event.Action != 0
			if event.Action == 1 && event.Key == int('p') {
				s.toggle_requested = true
			}
			if event.Action == 1 && event.Key == int('v') {
				if s.camera.Controller.Toggle(0.35) {
					s.syncLocalCameraVisibility()
				}
			}
			if event.Action == 1 && event.Key == gameui.KeyEscape {
				s.paused = true
				s.pauseSelection = 0
				g.Window().ReleaseMouse()
				g.Window().SetCursorVisible(true)
				g.SetUIMouse(0, 0)
			}
		case sdl2.EventMouseButton:
			s.mouse[event.Button] = event.Action != 0
		case sdl2.EventMouseMove:
			s.hud.ViewYaw += float32(event.MouseDX) * 0.0022 * g.Settings().MouseSensitivity
			s.hud.ViewPitch -= float32(event.MouseDY) * 0.0022 * g.Settings().MouseSensitivity
			s.hud.ViewPitch = clamp(s.hud.ViewPitch, -1.45, 1.45)
		case sdl2.EventResize:
			if event.Width > 0 && event.Height > 0 {
				if err := g.Renderer().Resize(event.Width, event.Height); err != nil {
					return false, err
				}
			}
		}
	}
	return false, nil
}

// pollPaused handles mouse/keys for the pause overlay.
func (d *arenaDriver) pollPaused() (bool, error) {
	s := d.session
	g := s.host
	in, err := g.PollUIInput()
	if err != nil {
		return false, err
	}
	s.pauseInput = in
	if in.Quit {
		g.Window().ReleaseMouse()
		g.Window().SetCursorVisible(true)
		s.quit = true
		return true, nil
	}
	pw, ph := float32(in.Width), float32(in.Height)
	for i := 0; i < 2; i++ {
		if pauseButtonRect(pw, ph, i).Contains(in.MouseX, in.MouseY) {
			s.pauseSelection = i
		}
	}
	if in.Pressed(gameui.KeyUp) || in.Pressed(gameui.KeyDown) {
		s.pauseSelection = (s.pauseSelection + 1) % 2
	}
	activate := in.Pressed(gameui.KeyEnter)
	for i := 0; i < 2; i++ {
		if in.Clicked && pauseButtonRect(pw, ph, i).Contains(in.ClickX, in.ClickY) {
			s.pauseSelection = i
			activate = true
		}
	}
	if in.Pressed(gameui.KeyEscape) {
		s.paused = false
		g.Window().CaptureMouse()
		s.keys = make(map[int]bool)
		s.mouse = make(map[int]bool)
		return false, nil
	}
	if activate == true {
		if s.pauseSelection == 0 {
			s.paused = false
			g.Window().CaptureMouse()
			s.keys = make(map[int]bool)
			s.mouse = make(map[int]bool)
			return false, nil
		}
		g.Window().ReleaseMouse()
		g.Window().SetCursorVisible(true)
		if g.InPlaytest() || g.MenuMode() {
			s.next = MenuSentinel
			s.quit = false
		} else {
			s.next = ""
			s.quit = true
		}
		return true, nil
	}
	return false, nil
}

// Present submits the Vulkan frame and recovers from stale swapchains.
func (d *arenaDriver) Present() error {
	g := d.session.host
	if err := g.Renderer().Frame(); err != nil {
		if errors.Is(err, vulkan.ErrOutOfDate) == false {
			return err
		}
		iw, ih := g.Window().Size()
		return g.Renderer().Resize(iw, ih)
	}
	return nil
}

// Sleep paces the arena loop.
func (d *arenaDriver) Sleep(duration time.Duration) {
	time.Sleep(duration)
}
