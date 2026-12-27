package arena

import (
	"errors"
	"fmt"
	"math"
	"time"

	engcamera "gokeen/engine/camera"
	"gokeen/engine/fx"
	maths "gokeen/engine/mathematics"
	"gokeen/engine/platforms/sdl2"
	"gokeen/engine/renderers/vulkan"
	"gokeen/engine/runtime"
	"gokeen/engine/ui"
	"gokeen/game/netplay"
	"gokeen/game/presentation"
	arenaPres "gokeen/game/presentation/arena"
	gamehud "gokeen/game/presentation/hud"
	gameui "gokeen/game/presentation/ui"
	"gokeen/game/presentation/viewmodel"
	"gokeen/game/session"
	"gokeen/levels"
)

type pendingInput struct {
	seq uint32
	cmd session.Command
	dt  float32
}

// playArenaClient runs a LAN client. Remote actors are interpolated from the
// snapshot history; the local Keen is predicted locally with the same movement
// kernel as the host and reconciled by replaying unacknowledged inputs.
func PlayClient(host Host, client *netplay.Client) (next string, quit bool, err error) {
	lobby := client.Lobby()
	levelID := levels.LevelID(lobby.Level)
	if levelID == "" {
		levelID = "arena"
	}
	var level *levels.Level
	if data := client.LevelDocument(); len(data) > 0 {
		lvl, lerr := host.Library().LoadBytes(data)
		if lerr != nil {
			return "", false, fmt.Errorf("load host level: %w", lerr)
		}
		level = lvl
	} else {
		lvl, _, lerr := host.Library().Load(levelID)
		if lerr != nil {
			return "", false, fmt.Errorf("load level %q: %w", levelID, lerr)
		}
		level = lvl
	}
	world, err := session.WorldFromLevel(host.Store(), level)
	if err != nil {
		return "", false, fmt.Errorf("build client collision world: %w", err)
	}
	if err := presentation.UploadLevelScene(host.Renderer(), host.Store(), level); err != nil {
		return "", false, fmt.Errorf("upload scene: %w", err)
	}
	mechSim, err := session.NewFromLevel(level, world, session.Config{})
	if err != nil {
		return "", false, fmt.Errorf("build client mechanics: %w", err)
	}
	mechDoors := mechSim.Doors()
	mechVisuals, err := arenaPres.SetupMechanics(host.Renderer(), mechSim.Elevators(), mechDoors)
	if err != nil {
		return "", false, err
	}
	latestElevators := mechSim.Elevators()
	keys := make(map[int]bool)
	mouse := make(map[int]bool)
	host.Window().SetTitle("GoKeen Arena (LAN)")
	host.Window().ReleaseMouse()
	host.Window().CaptureMouse()
	gunInst, err := arenaPres.NewViewmodelGun(host.Renderer(), host.Store())
	if err != nil {
		return "", false, fmt.Errorf("add viewmodel: %w", err)
	}
	gunInst.SetOverlay(true)
	tracers, err := arenaPres.NewTracers(host.Renderer(), host.Store(), 24)
	if err != nil {
		return "", false, fmt.Errorf("add tracer visual: %w", err)
	}

	localIndex := client.SessionIndex()
	scales := arenaPres.NewScales(host.Store())
	visuals := make(map[session.ActorID]*arenaPres.Visual)
	order := make([]session.ActorID, 0)
	actorCopies := make(map[session.ActorID]*session.Actor)
	localCopy := &session.Actor{}
	var localID session.ActorID
	initial_cam_mode := arenaPres.InitialCameraMode(level)
	var localVisual *arenaPres.Visual
	ensureVisual := func(id session.ActorID, a *session.Actor, value session.Actor) error {
		v, ok := visuals[id]
		if !ok {
			localPortal := a.Kind == session.KindKeen && a.Owner == localIndex && initial_cam_mode == engcamera.ModeFirstPerson
			created, err := arenaPres.NewVisual(host.Store(), host.Renderer(), a, localPortal, scales)
			if err != nil {
				return err
			}
			visuals[id] = created
			v = created
			if localPortal && a.Kind == session.KindKeen {
				localVisual = v
			}
			order = append(order, id)
		}
		*v.ActorRef() = value
		return nil
	}

	// Local movement prediction and reconciliation state.
	var predictor *session.Predictor
	var pending []pendingInput
	var lastSnapTick uint64
	var correctionOffset maths.Vec3

	batch := ui.Batch{}
	hud := arenaPres.NewHUD(level)
	cameraRig := arenaPres.NewCamera(level, mechSim.World, mechSim, initial_cam_mode)
	camController := cameraRig.Controller
	kindLookup := func(id session.ActorID) session.ActorKind {
		if a, ok := actorCopies[id]; ok {
			return a.Kind
		}
		return 0
	}
	actorLookup := func(id session.ActorID) *session.Actor {
		if a, ok := actorCopies[id]; ok {
			return a
		}
		return nil
	}
	audioDirector := arenaPres.NewAudio(host.Audio())
	defer audioDirector.StopArenaAmbience()
	audioDirector.StartArenaAmbience()
	audioDirector.UpdateAudioListener(level.Spawn.Position.Vector().Add(maths.V3(0, 2.75, 0)), session.AimDirection(hud.ViewYaw, 0))
	fxSys := fx.NewSystem(0xC0FFEE)
	vm := viewmodel.NewState()
	var lastGrounded bool
	var lastFallSpeed float32
	var moteTimer float32
	paused := false
	pauseSelection := 0
	const fixedDT = float32(1.0 / 120.0)
	var human *session.Actor
	hadSnapshot := false
	wasAlive := false

	reconcile := func() {
		latest, ok := client.LatestSnapshot()
		if !ok || latest.Tick == lastSnapTick {
			return
		}
		lastSnapTick = latest.Tick
		var auth *session.Actor
		for i := range latest.Actors {
			a := latest.Actors[i]
			if a.Kind == session.KindKeen && a.Owner == localIndex {
				cp := a
				auth = &cp
				break
			}
		}
		if auth == nil {
			return
		}
		if predictor == nil {
			predictor = session.NewPredictor(world, *auth)
			predictor.SetElevators(latest.Elevators)
			localID = auth.ID
			pending = nil
			correctionOffset = maths.Vec3{}
			wasAlive = auth.Alive
			return
		}
		oldPos := predictor.Actor.Position.Add(correctionOffset)
		prevAlive := predictor.Actor.Alive
		ack := client.AckSeq()
		kept := pending[:0]
		for _, p := range pending {
			if p.seq > ack {
				kept = append(kept, p)
			}
		}
		pending = kept
		predictor.Reconcile(*auth)
		predictor.SetElevators(latest.Elevators)
		if auth.Alive {
			for _, p := range pending {
				predictor.Step(p.cmd, p.dt)
			}
		}
		newPos := predictor.Actor.Position
		if auth.Alive && prevAlive {
			off := oldPos.Sub(newPos)
			if off.Length() > 1.0 {
				off = off.Normalize()
			}
			correctionOffset = off
		} else {
			correctionOffset = maths.Vec3{}
		}
		wasAlive = auth.Alive
	}

	drawAndPresent := func(overlay bool, dt float32) error {
		uiMouseX, uiMouseY := host.UIMouse()
		w, h := host.Renderer().Extent()
		if w <= 0 || h <= 0 {
			return nil
		}
		if human != nil {
			cameraRig.UpdateTargets(human, hud.ViewYaw, hud.ViewPitch)
		}
		cameraState := camController.Sample(dt)
		eye := cameraState.Eye
		aim := cameraState.Forward()
		up := cameraState.Up
		if human == nil {
			eye = level.Spawn.Position.Vector().Add(maths.V3(0, 2.75, 0))
			aim = session.AimDirection(hud.ViewYaw, 0)
			up = maths.V3(0, 1, 0)
		}
		vp := cameraState.ViewProjection(float32(w) / float32(h))
		host.Renderer().SetCamera(vp, eye)
		host.Renderer().SetClipPlanes(cameraState.Projection.Near, cameraState.Projection.Far)
		host.Renderer().SetScreenFX(arenaPres.ScreenFX(&hud, human, vp))
		audioDirector.UpdateAudioListener(eye, aim)
		right := aim.Cross(up).Normalize()
		if right.LengthSquared() < 1e-6 {
			right = maths.V3(1, 0, 0)
		}
		camUp := up
		if camUp.LengthSquared() < 1e-6 {
			camUp = maths.V3(0, 1, 0)
		}
		fxSys.Build(eye, right, camUp)
		fxSys.BuildBlood(eye, right, camUp)
		host.Renderer().SetFX(fxSys.Additive, fxSys.Alpha)
		host.Renderer().SetBlood(fxSys.Blood)
		arenaPres.UpdateMechanics(host.Renderer(), latestElevators, mechDoors, eye, aim, camUp, w, h, mechVisuals, fxSys)
		if human != nil && human.Alive && camController.Mode() != engcamera.ModeThirdPerson {
			gunInst.SetTransform(vm.Transform(eye, aim, right, camUp))
		} else {
			gunInst.SetTransform(maths.M4Scale(maths.Vec3{}))
		}

		batch.Reset(float32(w), float32(h))
		keenScore, alienScore := 0, 0
		winner := session.TeamNone
		if snap, ok := client.LatestSnapshot(); ok {
			keenScore, alienScore = snap.Score[session.TeamKeen], snap.Score[session.TeamAlien]
			winner = snap.Winner
		}
		gamehud.DrawArenaHUD(&batch, float32(w), float32(h), keenScore, alienScore, winner, human, hud)
		gamehud.DrawObjectives(&batch, float32(w), float32(h), mechSim.Objectives())
		if !hadSnapshot {
			pw2 := float32(360)
			px, py := float32(w)*0.5-pw2*0.5, float32(h)*0.5-46
			gameui.DrawPanel(&batch, px, py, pw2, 92)
			batch.TextCentered(float32(w)*0.5, py+20, 3, "CONNECTED", ui.ColorGreen)
			batch.TextCentered(float32(w)*0.5, py+58, 2, "WAITING FOR FIRST SNAPSHOT", ui.ColorDim)
		}
		if overlay {
			gamehud.DrawPauseOverlay(&batch, float32(w), float32(h), pauseSelection, uiMouseX, uiMouseY, "LAN CLIENT - INPUT PAUSED, HOST CONTINUES")
		}
		host.Renderer().SetUI(batch.Vertices)
		return nil
	}

	refreshSnapshot := func(dt float32) error {
		fxSys.Update(dt)
		fxSys.UpdateBlood(dt, world)
		arenaPres.ApplyFXLights(host.Renderer(), fxSys)
		// Decay visual prediction correction and message timers.
		if dt > 0 {
			if correctionOffset.LengthSquared() > 1e-6 {
				decay := float32(math.Exp(-float64(dt) / 0.09))
				correctionOffset = correctionOffset.Scale(decay)
				if correctionOffset.LengthSquared() < 1e-5 {
					correctionOffset = maths.Vec3{}
				}
			}
			if hud.LastMessageTTL > 0 {
				hud.LastMessageTTL -= dt
			}
			if hud.HitMarkerTTL > 0 {
				hud.HitMarkerTTL -= dt
			}
			if hud.RecoilTTL > 0 {
				hud.RecoilTTL -= dt
			}
			if hud.ChargeAlertTTL > 0 {
				hud.ChargeAlertTTL -= dt
			}
			arenaPres.DecayTracers(tracers, dt)
		}

		snap, ok := client.InterpolatedSnapshot(50*time.Millisecond, localIndex)
		latest, latestOK := client.LatestSnapshot()
		if !ok && !latestOK {
			return nil
		}
		hadSnapshot = true
		if !ok {
			snap = latest
		}
		if latestOK {
			latestElevators = latest.Elevators
			mechSim.ApplyScriptState(latest)
		}
		for i := range snap.Actors {
			a := snap.Actors[i]
			isLocal := a.Kind == session.KindKeen && a.Owner == localIndex
			if isLocal {
				ptr := localCopy
				actorCopies[a.ID] = ptr
				if err := ensureVisual(a.ID, ptr, a); err != nil {
					return err
				}
				localID = a.ID
				human = ptr
				continue
			}
			ptr, exists := actorCopies[a.ID]
			if !exists {
				copyVal := a
				ptr = &copyVal
				actorCopies[a.ID] = ptr
			}
			if err := ensureVisual(a.ID, ptr, a); err != nil {
				return err
			}
		}
		// Override the local actor copy with predicted movement while keeping
		// authoritative health/ammo/reload fields from the newest snapshot.
		if predictor != nil {
			if _, exists := actorCopies[localID]; exists {
				applyPredictedLocal(localCopy, predictor, correctionOffset, latest, localIndex)
				actorCopies[localID] = localCopy
				human = localCopy
			}
		}
		if human != nil && human.Alive && !wasAlive {
			hud.ViewYaw = 0
			hud.ViewPitch = 0
		}
		wasAlive = human != nil && human.Alive

		arenaPres.DecayHUD(&hud, dt, human)
		if human != nil && human.Alive {
			if human.Grounded && !lastGrounded && lastFallSpeed < -3.5 {
				strength := clamp01f((-lastFallSpeed - 3.5) / 9.0)
				fxSys.LandingDust(human.Position, [4]float32{}, strength)
				vm.OnLand(strength)
			}
			lastGrounded = human.Grounded
			lastFallSpeed = human.Velocity.Y
		} else {
			lastGrounded = false
			lastFallSpeed = 0
		}
		moteTimer -= dt
		if moteTimer <= 0 && human != nil {
			moteTimer = 0.16
			fxSys.SpawnMote(human.Position.Add(maths.V3(0, 1.4, 0)), 4.2, [4]float32{0.62, 0.74, 0.9, 0.16})
		}
		fxSys.ClearBlobShadows()
		for _, id := range order {
			v := visuals[id]
			arenaPres.UpdateVisual(v, scales, level, dt, actorLookup)
			if v.TakeExplosion() {
				arenaPres.SpawnAlienExplosion(fxSys, world, v.ActorRef(), host.Settings().Gore)
			}
			if !v.IsPortalOnly() {
				arenaPres.AddActorBlobShadow(host.Renderer(), fxSys, world, v.ActorRef())
			}
		}

		// Replicated gameplay events drive tracers, hit markers, and alerts.
		events := client.TakeEvents()
		var humanID session.ActorID
		if human != nil {
			humanID = human.ID
			audioDirector.UpdateAudioListener(human.Eye(), session.AimDirection(hud.ViewYaw, hud.ViewPitch))
		}
		for _, ev := range events {
			if ev.Actor == humanID && ev.Type == session.EventShot {
				vm.Kick()
			}
			if ev.Actor == humanID && ev.Type == session.EventRespawn {
				vm.Reset()
			}
			for _, id := range order {
				if v := visuals[id]; v != nil {
					v.HandleEvent(ev, humanID)
				}
			}
		}
		vm.Update(dt, arenaPres.ViewmodelInput(human, &hud))
		arenaPres.HandleEvents(events, &hud, tracers, human)
		audioDirector.HandleEvents(events, humanID, localIndex, kindLookup)
		arenaPres.HandleFX(fxSys, world, events, humanID, kindLookup, host.Settings().Gore)
		arenaPres.DrawTracers(tracers)
		return nil
	}

	leaveToMenu := func() (string, bool, error) {
		client.SendInput(session.Command{})
		host.Window().ReleaseMouse()
		host.Window().SetCursorVisible(true)
		if host.MenuMode() {
			return MenuSentinel, false, nil
		}
		return "", true, nil
	}

	resultNext := ""
	resultQuit := false
	var loop *runtime.Runtime

	finishFrame := func() {
		if host.AdvanceFrame() {
			resultNext = ""
			resultQuit = true
			if loop != nil {
				loop.Stop()
			}
		}
	}

	poll := func() (bool, error) {
		select {
		case <-host.Signals():
			host.Window().ReleaseMouse()
			host.Window().SetCursorVisible(true)
			resultQuit = true
			return true, nil
		default:
		}
		select {
		case <-client.WaitClosed():
			reason := client.DisconnectReason()
			if reason == "" {
				reason = "host ended the session"
			}
			host.SetLastMenuMessage("Disconnected: " + reason)
			next, quit, err := leaveToMenu()
			resultNext, resultQuit = next, quit
			return true, err
		default:
		}
		if paused {
			in, err := host.PollUIInput()
			if err != nil {
				return false, err
			}
			if in.Quit {
				host.Window().ReleaseMouse()
				resultQuit = true
				return true, nil
			}
			pw, ph := float32(in.Width), float32(in.Height)
			for i := 0; i < 2; i++ {
				if pauseButtonRect(pw, ph, i).Contains(in.MouseX, in.MouseY) {
					pauseSelection = i
				}
			}
			if in.Pressed(gameui.KeyUp) || in.Pressed(gameui.KeyDown) {
				pauseSelection = 1 - pauseSelection
			}
			activate := in.Pressed(gameui.KeyEnter)
			for i := 0; i < 2; i++ {
				if in.Clicked && pauseButtonRect(pw, ph, i).Contains(in.ClickX, in.ClickY) {
					pauseSelection = i
					activate = true
				}
			}
			if in.Pressed(gameui.KeyEscape) || (activate && pauseSelection == 0) {
				paused = false
				host.Window().CaptureMouse()
				keys = make(map[int]bool)
				mouse = make(map[int]bool)
				return false, nil
			}
			if activate && pauseSelection == 1 {
				next, quit, err := leaveToMenu()
				resultNext, resultQuit = next, quit
				return true, err
			}
			return false, nil
		}
		for {
			event, ok := host.Window().Poll()
			if !ok {
				break
			}
			switch event.Type {
			case sdl2.EventQuit:
				host.Window().ReleaseMouse()
				host.Window().SetCursorVisible(true)
				resultQuit = true
				return true, nil
			case sdl2.EventKey:
				keys[event.Key] = event.Action != 0
				if event.Action == 1 && event.Key == int('v') {
					if camController.Toggle(0.35) {
						portal_only := camController.Mode() != engcamera.ModeThirdPerson
						if localVisual != nil {
							localVisual.SetPortalOnly(portal_only)
						}
					}
				}
				if event.Action == 1 && event.Key == gameui.KeyEscape {
					paused = true
					pauseSelection = 0
					client.SendInput(session.Command{})
					host.Window().ReleaseMouse()
					host.Window().SetCursorVisible(true)
					host.SetUIMouse(0, 0)
				}
			case sdl2.EventMouseButton:
				mouse[event.Button] = event.Action != 0
			case sdl2.EventMouseMove:
				hud.ViewYaw += float32(event.MouseDX) * 0.0022 * host.Settings().MouseSensitivity
				hud.ViewPitch -= float32(event.MouseDY) * 0.0022 * host.Settings().MouseSensitivity
				hud.ViewPitch = clamp(hud.ViewPitch, -1.45, 1.45)
			case sdl2.EventResize:
				if event.Width > 0 && event.Height > 0 {
					if err := host.Renderer().Resize(event.Width, event.Height); err != nil {
						return false, err
					}
				}
			}
		}
		return false, nil
	}

	step := func(dt float32) error {
		_ = dt
		if paused {
			return nil
		}
		cmd := session.Command{
			Yaw: hud.ViewYaw, Pitch: hud.ViewPitch,
			Jump: keys[int(' ')], Fire: keys[int('f')] || mouse[1], Reload: keys[int('r')],
		}
		if keys[int('w')] || keys[gameui.KeyUp] {
			cmd.Forward = 1
		}
		if keys[int('s')] || keys[gameui.KeyDown] {
			cmd.Forward = -1
		}
		if keys[int('a')] || keys[gameui.KeyLeft] {
			cmd.Strafe = -1
		}
		if keys[int('d')] || keys[gameui.KeyRight] {
			cmd.Strafe = 1
		}
		reconcile()
		if predictor != nil && predictor.Actor.Alive {
			seq := client.SendInput(cmd)
			if seq != 0 {
				predictor.Step(cmd, fixedDT)
				pending = append(pending, pendingInput{seq: seq, cmd: cmd, dt: fixedDT})
				if len(pending) > 240 {
					pending = append([]pendingInput(nil), pending[len(pending)-240:]...)
				}
			}
		} else {
			client.SendInput(session.Command{})
		}
		return nil
	}

	render := func(alpha float32, frame_dt float32) error {
		_ = alpha
		dt := frame_dt
		if dt > 0.1 {
			dt = 0.1
		}
		if err := refreshSnapshot(dt); err != nil {
			return err
		}
		if err := drawAndPresent(paused, dt); err != nil {
			return err
		}
		finishFrame()
		return nil
	}

	present := func() error {
		if err := host.Renderer().Frame(); err != nil {
			if errors.Is(err, vulkan.ErrOutOfDate) == false {
				return err
			}
			iw, ih := host.Window().Size()
			return host.Renderer().Resize(iw, ih)
		}
		return nil
	}

	config := runtime.DefaultConfig()
	config.FixedStep = 1.0 / 120.0
	config.MaxFrameTime = 0.1
	config.MaxSteps = 16
	config.FrameLimit = 2 * time.Millisecond
	driver := &runtime.DriverFuncs{PollFunc: poll, PresentFunc: present, SleepFunc: time.Sleep}
	scene := &runtime.SceneFuncs{NameValue: "arena_client", StepFunc: step, RenderFunc: render}
	loop = runtime.NewRuntime(config, driver)
	loop.SetScene(scene)
	if err := loop.Run(); err != nil {
		return "", false, err
	}
	return resultNext, resultQuit, nil
}

func applyPredictedLocal(dst *session.Actor, predictor *session.Predictor, offset maths.Vec3, latest session.Snapshot, localIndex int) {
	if dst == nil || predictor == nil {
		return
	}
	*dst = predictor.Actor
	dst.Position = predictor.Actor.Position.Add(offset)
	// Keep authoritative HUD/combat fields (health, ammo, reload, respawn
	// state) from the newest snapshot, even when a fixed tick has not reconciled
	// the movement prediction yet.
	for i := range latest.Actors {
		a := latest.Actors[i]
		if a.Kind == session.KindKeen && a.Owner == localIndex {
			pos, vel, yaw, pitch, grounded := dst.Position, dst.Velocity, dst.Yaw, dst.Pitch, dst.Grounded
			*dst = a
			if predictor.Actor.Alive && a.Alive {
				dst.Position, dst.Velocity, dst.Yaw, dst.Pitch, dst.Grounded = pos, vel, yaw, pitch, grounded
			}
			return
		}
	}
}
