package main

import (
	"errors"
	"fmt"
	"math"
	"time"

	"gokeen/engine/animations"
	core "gokeen/engine/core"
	"gokeen/engine/fx"
	maths "gokeen/engine/mathematics"
	"gokeen/engine/platforms/sdl2"
	"gokeen/engine/renderers/vulkan"
	"gokeen/engine/ui"
	"gokeen/gameplay/netplay"
	"gokeen/gameplay/session"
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
func (g *gameRuntime) playArenaClient(client *netplay.Client) (next string, quit bool, err error) {
	lobby := client.Lobby()
	levelID := levels.LevelID(lobby.Level)
	if levelID == "" {
		levelID = "arena"
	}
	var level *levels.Level
	if data := client.LevelDocument(); len(data) > 0 {
		lvl, lerr := g.library.LoadBytes(data)
		if lerr != nil {
			return "", false, fmt.Errorf("load host level: %w", lerr)
		}
		level = lvl
	} else {
		lvl, _, lerr := g.library.Load(levelID)
		if lerr != nil {
			return "", false, fmt.Errorf("load level %q: %w", levelID, lerr)
		}
		level = lvl
	}
	world, err := session.WorldFromLevel(g.store, level)
	if err != nil {
		return "", false, fmt.Errorf("build client collision world: %w", err)
	}
	if err := g.renderer.UploadScene(g.store, level); err != nil {
		return "", false, fmt.Errorf("upload scene: %w", err)
	}
	mechSim, err := session.NewFromLevel(level, world, session.Config{})
	if err != nil {
		return "", false, fmt.Errorf("build client mechanics: %w", err)
	}
	mechDoors := mechSim.Doors()
	mechVisuals, err := setupMechanicsVisuals(g, mechSim.Elevators(), mechDoors)
	if err != nil {
		return "", false, err
	}
	latestElevators := mechSim.Elevators()
	g.keys = make(map[int]bool)
	g.mouse = make(map[int]bool)
	g.window.SetTitle("GoKeen Arena (LAN)")
	g.window.ReleaseMouse()
	g.window.CaptureMouse()
	gunInst, err := g.renderer.AddMeshInstance(g.store, "shared/mesh/item/gun")
	if err != nil {
		return "", false, fmt.Errorf("add viewmodel: %w", err)
	}
	gunInst.SetOverlay(true)
	tracers := make([]tracerEffect, 24)
	for i := range tracers {
		inst, err := g.renderer.AddMeshInstance(g.store, "shared/mesh/effect/laser_bolt")
		if err != nil {
			return "", false, fmt.Errorf("add tracer visual: %w", err)
		}
		inst.SetTransform(maths.M4Scale(maths.Vec3{}))
		tracers[i].instance = inst
	}

	localIndex := client.SessionIndex()
	yorpMesh, _ := g.store.Mesh("shared/mesh/enemy/yorp")
	yorpScale := float32(2.0) / (yorpMesh.Bounds.Max.Y - yorpMesh.Bounds.Min.Y)
	yorpOffsetY := -yorpMesh.Bounds.Min.Y * yorpScale
	gargMesh, _ := g.store.Mesh("shared/mesh/enemy/garg")
	gargScale := float32(2.9) / (gargMesh.Bounds.Max.Y - gargMesh.Bounds.Min.Y)
	gargOffsetY := -gargMesh.Bounds.Min.Y * gargScale
	vorticonMesh, _ := g.store.Mesh("shared/mesh/enemy/vorticon")
	vorticonScale := float32(2.4) / (vorticonMesh.Bounds.Max.Y - vorticonMesh.Bounds.Min.Y)
	vorticonOffsetY := -vorticonMesh.Bounds.Min.Y * vorticonScale
	keenMesh, _ := g.store.Mesh("shared/mesh/character/keen_skinned")
	keenScale := playerModelScale
	keenOffsetY := -keenMesh.Bounds.Min.Y * keenScale

	visuals := make(map[session.ActorID]*arenaVisual)
	order := make([]session.ActorID, 0)
	actorCopies := make(map[session.ActorID]*session.Actor)
	localCopy := &session.Actor{}
	var localID session.ActorID
	ensureVisual := func(id session.ActorID, a *session.Actor, value session.Actor) error {
		v, ok := visuals[id]
		if !ok {
			v = &arenaVisual{actor: a}
			switch a.Kind {
			case session.KindKeen:
				localPortal := a.Owner == localIndex
				inst, err := g.renderer.AddSkinnedInstance(g.store, "shared/mesh/character/keen_skinned", map[string]animations.ClipID{
					"walk": "shared/clip/character/keen_walk", "shoot": "shared/clip/character/keen_shoot",
					"jump": "shared/clip/character/keen_jump", "die": "shared/clip/character/keen_die",
				})
				if err != nil {
					return err
				}
				inst.SetClip("walk")
				inst.SetPaused(true)
				inst.SetPortalOnly(localPortal)
				v.keen = inst
				v.portalOnly = localPortal
				attachArenaRig(g.store, v, "shared/mesh/character/keen_skinned", keenRigSpec(keenScale), "")
				gunInst, err := g.renderer.AddMeshInstance(g.store, "shared/mesh/item/gun")
				if err != nil {
					return err
				}
				gunInst.SetTransform(maths.M4Scale(maths.Vec3{}))
				gunInst.SetPortalOnly(localPortal)
				v.gun = gunInst
			case session.KindYorp:
				inst, err := g.renderer.AddSkinnedInstance(g.store, "shared/mesh/enemy/yorp", map[string]animations.ClipID{
					"walk": "shared/clip/enemy/yorp_walk", "think": "shared/clip/enemy/yorp_think",
					"think2": "shared/clip/enemy/yorp_think2", "conk": "shared/clip/enemy/yorp_conk", "die": "shared/clip/enemy/yorp_die",
				})
				if err != nil {
					return err
				}
				inst.SetClip("walk")
				inst.SetPaused(true)
				v.yorp = inst
				v.dieDuration = alienDeathDuration(g.store, session.KindYorp)
				attachArenaRig(g.store, v, "shared/mesh/enemy/yorp", yorpRigSpec(yorpScale), "shared/clip/enemy/yorp_think")
			case session.KindGarg:
				inst, err := g.renderer.AddSkinnedInstance(g.store, "shared/mesh/enemy/garg", map[string]animations.ClipID{
					"think": "shared/clip/enemy/garg_think", "walk": "shared/clip/enemy/garg_walk", "run": "shared/clip/enemy/garg_run",
					"die": "shared/clip/enemy/garg_die", "dead": "shared/clip/enemy/garg_dead",
				})
				if err != nil {
					return err
				}
				inst.SetClip("think")
				v.garg = inst
				v.dieDuration = alienDeathDuration(g.store, session.KindGarg)
				attachArenaRig(g.store, v, "shared/mesh/enemy/garg", gargRigSpec(gargScale), "shared/clip/enemy/garg_think")
			case session.KindVorticon:
				inst, err := g.renderer.AddSkinnedInstance(g.store, "shared/mesh/enemy/vorticon", map[string]animations.ClipID{
					"idle": "shared/clip/enemy/vorticon_idle", "walk": "shared/clip/enemy/vorticon_walk",
					"run": "shared/clip/enemy/vorticon_run", "aim": "shared/clip/enemy/vorticon_aim",
					"fire": "shared/clip/enemy/vorticon_fire", "hurt": "shared/clip/enemy/vorticon_hurt",
					"die": "shared/clip/enemy/vorticon_die",
				})
				if err != nil {
					return err
				}
				inst.SetClip("idle")
				v.vorticon = inst
				attachArenaRig(g.store, v, "shared/mesh/enemy/vorticon", vorticonRigSpec(vorticonScale), "shared/clip/enemy/vorticon_idle")
			}
			visuals[id] = v
			order = append(order, id)
		}
		*v.actor = value
		return nil
	}

	// Local movement prediction and reconciliation state.
	var predictor *session.Predictor
	var pending []pendingInput
	var lastSnapTick uint64
	var correctionOffset maths.Vec3

	batch := ui.Batch{}
	hud := arenaHudState{}
	spawnAngles := spawnPitchYaw(level)
	hud.viewYaw = spawnAngles.yaw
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
	defer g.stopArenaAmbience()
	g.startArenaAmbience()
	g.updateAudioListener(level.Spawn.Position.Vector().Add(maths.V3(0, 2.75, 0)), session.AimDirection(hud.viewYaw, 0))
	fxSys := fx.NewSystem(0xC0FFEE)
	vm := newViewmodelState()
	var lastGrounded bool
	var lastFallSpeed float32
	var moteTimer float32
	paused := false
	pauseSelection := 0
	wall := core.NewWallClock()
	cfgClock := core.NewClock(120)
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

	drawAndPresent := func(overlay bool) error {
		w, h := g.renderer.Extent()
		if w <= 0 || h <= 0 {
			return nil
		}
		eye := level.Spawn.Position.Vector().Add(maths.V3(0, 2.75, 0))
		yaw := spawnAngles.yaw
		pitch := float32(0)
		if human != nil {
			eye = human.Eye()
			yaw, pitch = hud.viewYaw, hud.viewPitch
		}
		aim := session.AimDirection(yaw, pitch)
		up := maths.V3(0, 1, 0)
		view := maths.LookAtRH(eye, eye.Add(aim), up)
		proj := maths.PerspectiveRH(75*maths.DegToRad, float32(w)/float32(h), 0.05, 250)
		vp := proj.Mul(view)
		g.renderer.SetCamera(vp, eye)
		g.renderer.SetClipPlanes(0.05, 250)
		g.renderer.SetScreenFX(arenaScreenFX(&hud, human, vp))
		g.updateAudioListener(eye, aim)
		right := aim.Cross(up).Normalize()
		if right.LengthSquared() < 1e-6 {
			right = maths.V3(1, 0, 0)
		}
		camUp := right.Cross(aim).Normalize()
		if camUp.LengthSquared() < 1e-6 {
			camUp = up
		}
		fxSys.Build(eye, right, camUp)
		fxSys.BuildBlood(eye, right, camUp)
		g.renderer.SetFX(fxSys.Additive, fxSys.Alpha)
		g.renderer.SetBlood(fxSys.Blood)
		updateMechanicsVisuals(g, latestElevators, mechDoors, eye, aim, camUp, w, h, mechVisuals, fxSys)
		if human != nil && human.Alive {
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
		drawArenaHUD(&batch, float32(w), float32(h), keenScore, alienScore, winner, human, hud)
		if !hadSnapshot {
			pw2 := float32(360)
			px, py := float32(w)*0.5-pw2*0.5, float32(h)*0.5-46
			drawPanel(&batch, px, py, pw2, 92)
			batch.TextCentered(float32(w)*0.5, py+20, 3, "CONNECTED", ui.ColorGreen)
			batch.TextCentered(float32(w)*0.5, py+58, 2, "WAITING FOR FIRST SNAPSHOT", ui.ColorDim)
		}
		if overlay {
			drawPauseOverlay(&batch, float32(w), float32(h), pauseSelection, g.uiMouseX, g.uiMouseY, "LAN CLIENT - INPUT PAUSED, HOST CONTINUES")
		}
		g.renderer.SetUI(batch.Vertices)
		if err := g.renderer.Frame(); err != nil {
			if errors.Is(err, vulkan.ErrOutOfDate) {
				iw, ih := g.window.Size()
				if err := g.renderer.Resize(iw, ih); err != nil {
					return err
				}
			} else {
				return err
			}
		}
		g.frameCount++
		return nil
	}

	refreshSnapshot := func(dt float32) error {
		fxSys.Update(dt)
		fxSys.UpdateBlood(dt, world)
		g.applyFXLights(fxSys)
		// Decay visual prediction correction and message timers.
		if dt > 0 {
			if correctionOffset.LengthSquared() > 1e-6 {
				decay := float32(math.Exp(-float64(dt) / 0.09))
				correctionOffset = correctionOffset.Scale(decay)
				if correctionOffset.LengthSquared() < 1e-5 {
					correctionOffset = maths.Vec3{}
				}
			}
			if hud.lastMessageTTL > 0 {
				hud.lastMessageTTL -= dt
			}
			if hud.hitMarkerTTL > 0 {
				hud.hitMarkerTTL -= dt
			}
			if hud.recoilTTL > 0 {
				hud.recoilTTL -= dt
			}
			if hud.chargeAlertTTL > 0 {
				hud.chargeAlertTTL -= dt
			}
			for i := range tracers {
				if tracers[i].ttl > 0 {
					tracers[i].ttl -= dt
					if tracers[i].ttl <= 0 {
						tracers[i].instance.SetTransform(maths.M4Scale(maths.Vec3{}))
					}
				}
			}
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
			hud.viewYaw = 0
			hud.viewPitch = 0
		}
		wasAlive = human != nil && human.Alive

		if hud.damageTTL > 0 {
			hud.damageTTL -= dt
		}
		if hud.shockTTL > 0 {
			hud.shockTTL -= dt
		}
		if hud.flash > 0 {
			hud.flash -= dt * 2.5
			if hud.flash < 0 {
				hud.flash = 0
			}
		}
		targetFade := float32(0)
		if human != nil && !human.Alive {
			targetFade = 0.6
		}
		hud.fade += (targetFade - hud.fade) * float32(1-math.Exp(-float64(dt*10)))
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
			switch {
			case v.yorp != nil:
				updateYorpVisual(v, yorpScale, yorpOffsetY, dt, actorLookup)
			case v.garg != nil:
				updateGargVisual(v, gargParams(level, gargScale, gargOffsetY), dt, actorLookup)
			case v.vorticon != nil:
				updateVorticonVisual(v, vorticonScale, vorticonOffsetY, dt, actorLookup)
			case v.keen != nil:
				updateKeenVisual(v, keenScale, keenOffsetY, dt)
			}
			if v.explodePending {
				v.explodePending = false
				g.spawnAlienExplosion(fxSys, world, v.actor)
			}
			if !v.portalOnly {
				g.addActorBlobShadow(fxSys, world, v.actor)
			}
		}

		// Replicated gameplay events drive tracers, hit markers, and alerts.
		events := client.TakeEvents()
		var humanID session.ActorID
		if human != nil {
			humanID = human.ID
			g.updateAudioListener(human.Eye(), session.AimDirection(hud.viewYaw, hud.viewPitch))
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
					v.handleEvent(ev, humanID)
				}
			}
		}
		vm.Update(dt, viewmodelInputFrom(human, &hud))
		handleArenaEvents(events, &hud, tracers, human)
		g.handleArenaAudioEvents(events, humanID, localIndex, kindLookup)
		g.handleArenaFX(fxSys, world, events, humanID, kindLookup)
		for i := range tracers {
			if tracers[i].ttl <= 0 {
				continue
			}
			start, end := tracers[i].start, tracers[i].end
			if end.Sub(start).Length() < 0.05 {
				continue
			}
			tracers[i].instance.SetTransform(beamMatrix(start, end, 0.035))
		}
		return nil
	}

	leaveToMenu := func() (string, bool, error) {
		client.SendInput(session.Command{})
		g.window.ReleaseMouse()
		g.window.SetCursorVisible(true)
		if g.cfg.menu {
			return menuSentinel, false, nil
		}
		return "", true, nil
	}

	running := true
	for running {
		start := time.Now()
		select {
		case <-g.signals:
			g.window.ReleaseMouse()
			g.window.SetCursorVisible(true)
			return "", true, nil
		default:
		}
		select {
		case <-client.WaitClosed():
			reason := client.DisconnectReason()
			if reason == "" {
				reason = "host ended the session"
			}
			g.lastMenuMessage = "Disconnected: " + reason
			return leaveToMenu()
		default:
		}
		if paused {
			in, err := g.pollUIInput()
			if err != nil {
				return "", false, err
			}
			if in.Quit {
				g.window.ReleaseMouse()
				return "", true, nil
			}
			pw, ph := float32(in.Width), float32(in.Height)
			for i := 0; i < 2; i++ {
				if pauseButtonRect(pw, ph, i).contains(in.MouseX, in.MouseY) {
					pauseSelection = i
				}
			}
			if in.pressed(keyUp) || in.pressed(keyDown) {
				pauseSelection = 1 - pauseSelection
			}
			activate := in.pressed(keyEnter)
			for i := 0; i < 2; i++ {
				if in.Clicked && pauseButtonRect(pw, ph, i).contains(in.ClickX, in.ClickY) {
					pauseSelection = i
					activate = true
				}
			}
			if in.pressed(keyEscape) || (activate && pauseSelection == 0) {
				paused = false
				g.window.CaptureMouse()
				g.keys = make(map[int]bool)
				g.mouse = make(map[int]bool)
				wall = core.NewWallClock()
				continue
			}
			if activate && pauseSelection == 1 {
				return leaveToMenu()
			}
			dt := float32(wall.Delta())
			if dt > 0.1 {
				dt = 0.1
			}
			if err := refreshSnapshot(dt); err != nil {
				return "", false, err
			}
			if err := drawAndPresent(true); err != nil {
				return "", false, err
			}
			if g.cfg.frames > 0 && g.frameCount >= g.cfg.frames {
				return "", true, nil
			}
			if elapsed := time.Since(start); elapsed < 8*time.Millisecond {
				time.Sleep(8*time.Millisecond - elapsed)
			}
			continue
		}

		for {
			event, ok := g.window.Poll()
			if !ok {
				break
			}
			switch event.Type {
			case sdl2.EventQuit:
				g.window.ReleaseMouse()
				return "", true, nil
			case sdl2.EventKey:
				g.keys[event.Key] = event.Action != 0
				if event.Action == 1 && event.Key == keyEscape {
					paused = true
					pauseSelection = 0
					client.SendInput(session.Command{})
					g.window.ReleaseMouse()
					g.window.SetCursorVisible(true)
					g.uiMouseX = 0
					g.uiMouseY = 0
				}
			case sdl2.EventMouseButton:
				g.mouse[event.Button] = event.Action != 0
			case sdl2.EventMouseMove:
				hud.viewYaw += float32(event.MouseDX) * 0.0022 * g.settings.MouseSensitivity
				hud.viewPitch -= float32(event.MouseDY) * 0.0022 * g.settings.MouseSensitivity
				hud.viewPitch = clamp(hud.viewPitch, -1.45, 1.45)
			case sdl2.EventResize:
				if event.Width > 0 && event.Height > 0 {
					if err := g.renderer.Resize(event.Width, event.Height); err != nil {
						return "", false, err
					}
				}
			}
		}
		if paused {
			continue
		}
		frameSeconds := wall.Delta()
		dt := float32(frameSeconds)
		if dt > 0.1 {
			dt = 0.1
		}
		steps, _ := cfgClock.Advance(float64(frameSeconds))
		cmd := session.Command{
			Yaw: hud.viewYaw, Pitch: hud.viewPitch,
			Jump: g.keys[int(' ')], Fire: g.keys[int('f')] || g.mouse[1], Reload: g.keys[int('r')],
		}
		if g.keys[int('w')] || g.keys[keyUp] {
			cmd.Forward = 1
		}
		if g.keys[int('s')] || g.keys[keyDown] {
			cmd.Forward = -1
		}
		if g.keys[int('a')] || g.keys[keyLeft] {
			cmd.Strafe = -1
		}
		if g.keys[int('d')] || g.keys[keyRight] {
			cmd.Strafe = 1
		}
		for i := 0; i < steps; i++ {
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
		}
		if err := refreshSnapshot(dt); err != nil {
			return "", false, err
		}
		if err := drawAndPresent(false); err != nil {
			return "", false, err
		}
		if g.cfg.frames > 0 && g.frameCount >= g.cfg.frames {
			return "", true, nil
		}
		if elapsed := time.Since(start); elapsed < 2*time.Millisecond {
			time.Sleep(2*time.Millisecond - elapsed)
		}
	}
	return "", true, nil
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
