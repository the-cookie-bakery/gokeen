package main

import (
	"errors"
	"fmt"
	"math"
	"time"

	"gokeen/engine/animations"
	"gokeen/engine/core"
	"gokeen/engine/fx"
	maths "gokeen/engine/mathematics"
	"gokeen/engine/platforms/sdl2"
	"gokeen/engine/renderers/vulkan"
	"gokeen/engine/ui"
	"gokeen/gameplay/netplay"
	"gokeen/gameplay/session"
	"gokeen/levels"
)

type arenaVisual struct {
	actor       *session.Actor
	yorp        *vulkan.SkinnedInstance
	garg        *vulkan.SkinnedInstance
	keen        *vulkan.SkinnedInstance
	gun         *vulkan.MeshInstance
	rig         *animations.LocomotionRig
	rigSkeleton *animations.Skeleton
	rigClip     *animations.Clip
	rigTime     float32
	deadFor     float32
}

type tracerEffect struct {
	instance *vulkan.MeshInstance
	start    maths.Vec3
	end      maths.Vec3
	ttl      float32
}

type arenaHudState struct {
	viewYaw        float32
	viewPitch      float32
	lastMessage    string
	lastMessageTTL float32
	hitMarkerTTL   float32
	recoilTTL      float32
	chargeAlertTTL float32
}

func (g *gameRuntime) playArena(id levels.LevelID) (next string, quit bool, err error) {
	return g.playArenaSession(id, []session.PlayerConfig{{Name: "Player", Team: session.TeamKeen}}, nil)
}

func (g *gameRuntime) playArenaHost(id levels.LevelID, hostNet *netplay.Host, players []session.PlayerConfig) (next string, quit bool, err error) {
	return g.playArenaSession(id, players, hostNet)
}

func (g *gameRuntime) playArenaSession(id levels.LevelID, players []session.PlayerConfig, hostNet *netplay.Host) (next string, quit bool, err error) {
	level, err := levels.LoadEmbedded(id, levels.StoreResolver{Store: g.store}, nil)
	if err != nil {
		return "", false, fmt.Errorf("load embedded level: %w", err)
	}
	world, err := session.WorldFromLevel(g.store, level)
	if err != nil {
		return "", false, fmt.Errorf("build arena collision: %w", err)
	}
	cfg := session.Config{
		Players:   players,
		YorpCount: g.cfg.yorpCount,
		GargCount: g.cfg.gargCount,
	}
	if hostNet != nil {
		settings := hostNet.Lobby().Settings
		cfg.YorpCount = settings.YorpCount
		cfg.GargCount = settings.GargCount
		cfg.ScoreLimit = settings.ScoreLimit
	}
	sim, err := session.NewFromLevel(level, world, cfg)
	if err != nil {
		return "", false, fmt.Errorf("create arena session: %w", err)
	}
	if err := g.renderer.UploadScene(g.store, level); err != nil {
		return "", false, fmt.Errorf("upload scene: %w", err)
	}

	// Fresh input state per level so stale keys do not leak in from a prior level.
	g.keys = make(map[int]bool)
	g.mouse = make(map[int]bool)

	visuals := make([]*arenaVisual, 0, len(sim.Actors()))
	yorpMesh, _ := g.store.Mesh("yorp_skinned")
	yorpScale := float32(2.0) / (yorpMesh.Bounds.Max.Y - yorpMesh.Bounds.Min.Y)
	yorpOffsetY := -yorpMesh.Bounds.Min.Y * yorpScale
	gargMesh, _ := g.store.Mesh("garg")
	gargScale := float32(2.9) / (gargMesh.Bounds.Max.Y - gargMesh.Bounds.Min.Y)
	gargOffsetY := -gargMesh.Bounds.Min.Y * gargScale
	keenMesh, _ := g.store.Mesh("player_keen_skinned")
	keenScale := playerModelScale
	keenOffsetY := -keenMesh.Bounds.Min.Y * keenScale
	keenClips := map[string]animations.ClipID{
		"walk": "clip_keen_walk", "shoot": "clip_keen_shoot",
		"jump": "clip_keen_jump", "die": "clip_keen_die",
	}
	for _, a := range sim.Actors() {
		v := &arenaVisual{actor: a}
		switch a.Kind {
		case session.KindKeen:
			if a.Owner == 0 {
				// The local first-person Keen is never drawn as a world model.
				break
			}
			inst, err := g.renderer.AddSkinnedInstance(g.store, "player_keen_skinned", keenClips)
			if err != nil {
				return "", false, fmt.Errorf("add keen visual: %w", err)
			}
			inst.SetClip("walk")
			inst.SetPaused(true)
			v.keen = inst
			attachArenaRig(g.store, v, "player_keen_skinned", keenRigSpec(keenScale), "")
			gunInst, err := g.renderer.AddMeshInstance(g.store, "item_gun")
			if err != nil {
				return "", false, fmt.Errorf("add keen gun visual: %w", err)
			}
			gunInst.SetTransform(maths.M4Scale(maths.Vec3{}))
			v.gun = gunInst
		case session.KindYorp:
			inst, err := g.renderer.AddSkinnedInstance(g.store, "yorp_skinned", map[string]animations.ClipID{
				"walk": "clip_yorp_walk", "think": "clip_yorp_think",
				"think2": "clip_yorp_think2", "conk": "clip_yorp_conk", "die": "clip_yorp_die",
			})
			if err != nil {
				return "", false, fmt.Errorf("add yorp visual: %w", err)
			}
			inst.SetClip("walk")
			inst.SetPaused(true)
			v.yorp = inst
			attachArenaRig(g.store, v, "yorp_skinned", yorpRigSpec(yorpScale), "clip_yorp_think")
		case session.KindGarg:
			inst, err := g.renderer.AddSkinnedInstance(g.store, "garg", map[string]animations.ClipID{
				"think": "clip_garg_think",
				"walk":  "clip_garg_walk",
				"run":   "clip_garg_run",
				"die":   "clip_garg_die",
				"dead":  "clip_garg_dead",
			})
			if err != nil {
				return "", false, fmt.Errorf("add garg visual: %w", err)
			}
			inst.SetClip("think")
			v.garg = inst
			attachArenaRig(g.store, v, "garg", gargRigSpec(gargScale), "clip_garg_think")
		}
		visuals = append(visuals, v)
	}

	// First-person viewmodel and a small tracer pool. The crosshair and HUD are
	// drawn by the 2D UI pipeline.
	gunInst, err := g.renderer.AddMeshInstance(g.store, "item_gun")
	if err != nil {
		return "", false, fmt.Errorf("add viewmodel: %w", err)
	}
	tracers := make([]tracerEffect, 24)
	for i := range tracers {
		inst, err := g.renderer.AddMeshInstance(g.store, "laser_bolt")
		if err != nil {
			return "", false, fmt.Errorf("add tracer visual: %w", err)
		}
		inst.SetTransform(maths.M4Scale(maths.Vec3{}))
		tracers[i].instance = inst
	}

	hud := arenaHudState{viewYaw: float32(spawnPitchYaw(level).yaw)}
	human := sim.ActorByOwner(0)
	var localID session.ActorID
	if human != nil {
		hud.viewPitch = 0
		localID = human.ID
	}
	kindLookup := func(id session.ActorID) session.ActorKind {
		if a := sim.Actor(id); a != nil {
			return a.Kind
		}
		return 0
	}
	defer g.stopArenaAmbience()
	g.startArenaAmbience()
	g.updateAudioListener(level.Spawn.Position.Vector().Add(maths.V3(0, 2.75, 0)), session.AimDirection(hud.viewYaw, hud.viewPitch))
	fxSys := fx.NewSystem(0xC0FFEE)
	cfgClock := core.NewClock(120)
	wall := core.NewWallClock()
	const fixedDT = float32(1.0 / 120.0)
	var pendingNetEvents []session.Event
	g.window.SetTitle("GoKeen Arena")
	g.window.CaptureMouse()
	batch := ui.Batch{}
	paused := false
	pauseSelection := 0
	running := true
	for running {
		start := time.Now()
		select {
		case <-g.signals:
			g.window.ReleaseMouse()
			return "", true, nil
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
			if in.pressed(keyUp) {
				pauseSelection = (pauseSelection + 1) % 2
			}
			if in.pressed(keyDown) {
				pauseSelection = (pauseSelection + 1) % 2
			}
			activate := in.pressed(keyEnter)
			for i := 0; i < 2; i++ {
				if in.Clicked && pauseButtonRect(pw, ph, i).contains(in.ClickX, in.ClickY) {
					pauseSelection = i
					activate = true
				}
			}
			if in.pressed(keyEscape) {
				paused = false
				g.window.CaptureMouse()
				g.keys = make(map[int]bool)
				g.mouse = make(map[int]bool)
				wall = core.NewWallClock()
				continue
			}
			if activate {
				if pauseSelection == 0 {
					paused = false
					g.window.CaptureMouse()
					g.keys = make(map[int]bool)
					g.mouse = make(map[int]bool)
					wall = core.NewWallClock()
					continue
				}
				g.window.ReleaseMouse()
				g.window.SetCursorVisible(true)
				if g.cfg.menu {
					return menuSentinel, false, nil
				}
				return "", true, nil
			}
			// Keep FX billboards oriented to the current camera while paused.
			pEye := level.Spawn.Position.Vector().Add(maths.V3(0, 2.75, 0))
			pAim := session.AimDirection(hud.viewYaw, hud.viewPitch)
			if human != nil {
				pEye = human.Eye()
			}
			pRight := pAim.Cross(maths.V3(0, 1, 0)).Normalize()
			if pRight.LengthSquared() < 1e-6 {
				pRight = maths.V3(1, 0, 0)
			}
			pUp := pRight.Cross(pAim).Normalize()
			fxSys.Build(pEye, pRight, pUp)
			fxSys.BuildBlood(pEye, pRight, pUp)
			g.renderer.SetFX(fxSys.Additive, fxSys.Alpha)
			g.renderer.SetBlood(fxSys.Blood)
			batch.Reset(pw, ph)
			drawArenaHUD(&batch, pw, ph, sim.Score(session.TeamKeen), sim.Score(session.TeamAlien), sim.Winner(), human, hud)
			pauseSubtitle := "SOLO PRACTICE - SIMULATION STOPPED"
			if hostNet != nil {
				pauseSubtitle = "HOSTING LAN GAME - PAUSED FOR ALL PLAYERS"
			}
			drawPauseOverlay(&batch, pw, ph, pauseSelection, in.MouseX, in.MouseY, pauseSubtitle)
			g.renderer.SetUI(batch.Vertices)
			if err := g.renderer.Frame(); err != nil {
				if errors.Is(err, vulkan.ErrOutOfDate) {
					iw, ih := g.window.Size()
					if err := g.renderer.Resize(iw, ih); err != nil {
						return "", false, err
					}
				} else {
					return "", false, err
				}
			}
			g.frameCount++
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
		human = sim.ActorByOwner(0)
		cmd := session.Command{
			Yaw: hud.viewYaw, Pitch: hud.viewPitch,
			Jump:   g.keys[int(' ')],
			Fire:   g.keys[int('f')] || g.mouse[1],
			Reload: g.keys[int('r')],
		}
		if g.keys[int('w')] || g.keys[1073741906] {
			cmd.Forward = 1
		}
		if g.keys[int('s')] || g.keys[1073741905] {
			cmd.Forward = -1
		}
		if g.keys[int('a')] || g.keys[1073741904] {
			cmd.Strafe = -1
		}
		if g.keys[int('d')] || g.keys[1073741903] {
			cmd.Strafe = 1
		}

		steps, _ := cfgClock.Advance(float64(frameSeconds))
		for i := 0; i < steps; i++ {
			if hostNet != nil {
				hostNet.ApplyRemoteInputs(sim)
			}
			if human != nil && human.Alive {
				sim.SetCommand(0, cmd)
			} else {
				sim.SetCommand(0, session.Command{})
			}
			events := sim.Step(fixedDT)
			handleArenaEvents(events, &hud, tracers, human)
			g.handleArenaAudioEvents(events, localID, 0, kindLookup)
			g.handleArenaFX(fxSys, world, events, localID, kindLookup)
			if hostNet != nil {
				pendingNetEvents = append(pendingNetEvents, events...)
				if len(pendingNetEvents) > 12 {
					pendingNetEvents = append([]session.Event(nil), pendingNetEvents[len(pendingNetEvents)-12:]...)
				}
				if sim.Tick()%2 == 0 {
					hostNet.BroadcastSnapshot(sim, pendingNetEvents)
					pendingNetEvents = pendingNetEvents[:0]
				}
			}
		}

		// Advance visual effects and player-visible actors.
		fxSys.Update(dt)
		fxSys.UpdateBlood(dt, world)
		g.applyFXLights(fxSys)
		human = sim.ActorByOwner(0)
		fxSys.ClearBlobShadows()
		for _, v := range visuals {
			switch {
			case v.yorp != nil:
				updateYorpVisual(v, yorpScale, yorpOffsetY, dt)
			case v.garg != nil:
				updateGargVisual(v, gargParams(level, gargScale, gargOffsetY), dt)
			case v.keen != nil:
				updateKeenVisual(v, keenScale, keenOffsetY, dt)
			}
			g.addActorBlobShadow(fxSys, world, v.actor)
		}

		// Update short-lived weapon feedback timers and tracer visuals.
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
			if tracers[i].ttl <= 0 {
				continue
			}
			tracers[i].ttl -= dt
			if tracers[i].ttl <= 0 {
				tracers[i].instance.SetTransform(maths.M4Scale(maths.Vec3{}))
				continue
			}
			start := tracers[i].start
			end := tracers[i].end
			if end.Sub(start).Length() < 0.05 {
				continue
			}
			tracers[i].instance.SetTransform(beamMatrix(start, end, 0.035))
		}

		w, h := g.renderer.Extent()
		batch.Reset(float32(w), float32(h))
		if human != nil && w > 0 && h > 0 {
			eye := human.Eye()
			aim := session.AimDirection(hud.viewYaw, hud.viewPitch)
			up := maths.V3(0, 1, 0)
			right := aim.Cross(up).Normalize()
			if right.LengthSquared() < 1e-6 {
				right = maths.V3(1, 0, 0)
			}
			view := maths.LookAtRH(eye, eye.Add(aim), up)
			proj := maths.PerspectiveRH(75*maths.DegToRad, float32(w)/float32(h), 0.05, 250)
			g.renderer.SetCamera(proj.Mul(view), eye)
			g.updateAudioListener(eye, aim)
			camUp := right.Cross(aim).Normalize()
			if camUp.LengthSquared() < 1e-6 {
				camUp = up
			}
			fxSys.Build(eye, right, camUp)
			fxSys.BuildBlood(eye, right, camUp)
			g.renderer.SetFX(fxSys.Additive, fxSys.Alpha)
			g.renderer.SetBlood(fxSys.Blood)

			if human.Alive {
				// Viewmodel sits in front of the camera so it never needs a
				// separate depth pass. Recoil nudges it toward the camera.
				recoil := hud.recoilTTL / 0.08
				if recoil < 0 {
					recoil = 0
				}
				// Keep the viewmodel closer than the player capsule radius so
				// it never clips into nearby walls.
				gunPos := eye.Add(aim.Scale(0.54 - recoil*0.04)).Add(right.Scale(0.25)).Add(camUp.Scale(-0.20))
				gunModel := maths.M4Translate(gunPos).
					Mul(maths.M4Rotation(quatFromForward(aim))).
					Mul(maths.M4Scale(maths.V3(0.16, 0.16, 0.16)))
				gunInst.SetTransform(gunModel)
			} else {
				gunInst.SetTransform(maths.M4Scale(maths.Vec3{}))
			}
		} else {
			gunInst.SetTransform(maths.M4Scale(maths.Vec3{}))
			g.renderer.SetFX(nil, nil)
			g.renderer.SetBlood(nil)
		}

		drawArenaHUD(&batch, float32(w), float32(h), sim.Score(session.TeamKeen), sim.Score(session.TeamAlien), sim.Winner(), human, hud)
		g.renderer.SetUI(batch.Vertices)
		if err := g.renderer.Frame(); err != nil {
			if errors.Is(err, vulkan.ErrOutOfDate) {
				w, h := g.window.Size()
				if err := g.renderer.Resize(w, h); err != nil {
					return "", false, err
				}
			} else {
				return "", false, err
			}
		}
		g.frameCount++
		if g.cfg.frames > 0 && g.frameCount >= g.cfg.frames {
			return "", true, nil
		}
		// Keep the loop from spinning flat-out on fast machines; the fixed
		// clock still determines simulation steps.
		if elapsed := time.Since(start); elapsed < 2*time.Millisecond {
			time.Sleep(2*time.Millisecond - elapsed)
		}
	}
	return "", true, nil
}

type spawnAngles struct {
	pitch, yaw float32
}

func spawnPitchYaw(level *levels.Level) spawnAngles {
	if level == nil {
		return spawnAngles{}
	}
	r := level.Spawn.Rotation
	return spawnAngles{pitch: r[0] * maths.DegToRad, yaw: r[1] * maths.DegToRad}
}

func handleArenaEvents(events []session.Event, hud *arenaHudState, tracers []tracerEffect, human *session.Actor) {
	for _, ev := range events {
		switch ev.Type {
		case session.EventShot:
			hud.recoilTTL = 0.08
		case session.EventHit:
			if human != nil && ev.Actor == human.ID {
				hud.hitMarkerTTL = 0.12
				if ev.Headshot {
					hud.lastMessage = "HEADSHOT"
				} else {
					hud.lastMessage = "HIT"
				}
				hud.lastMessageTTL = 0.5
			}
		case session.EventKill:
			if human != nil && ev.Actor == human.ID {
				hud.lastMessage = "ALIEN DOWN"
				hud.lastMessageTTL = 1.0
			}
		case session.EventChargeStart:
			hud.chargeAlertTTL = 0.7
			hud.lastMessage = "GARG CHARGING"
			hud.lastMessageTTL = 0.7
		case session.EventReloadStart:
			if human != nil && ev.Actor == human.ID {
				hud.lastMessage = "RELOADING"
				hud.lastMessageTTL = 0.8
			}
		case session.EventRespawn:
			if human != nil && ev.Actor == human.ID {
				hud.viewYaw = 0
				hud.viewPitch = 0
				hud.lastMessage = "RESPAWNED"
				hud.lastMessageTTL = 1.0
			}
		}
	}
}

type gargVisualParams struct {
	scale   float32
	offsetY float32
}

func gargParams(_ *levels.Level, scale, offsetY float32) gargVisualParams {
	return gargVisualParams{scale: scale, offsetY: offsetY}
}

func arenaIdleBase(v *arenaVisual, dt float32) []maths.Transform {
	if v.rigClip == nil || v.rigClip.Duration <= 0 {
		return nil
	}
	v.rigTime += dt
	dur := v.rigClip.Duration
	if v.rigTime >= dur {
		v.rigTime -= dur * float32(int(v.rigTime/dur))
	}
	return v.rig.BasePose(v.rigClip, v.rigTime)
}

func updateYorpVisual(v *arenaVisual, scale, offsetY, dt float32) {
	a := v.actor
	speed := float32(math.Sqrt(float64(a.Velocity.X*a.Velocity.X + a.Velocity.Z*a.Velocity.Z)))
	if !a.Alive {
		v.deadFor += dt
		v.yorp.ClearLocalPose()
		v.yorp.SetPaused(false)
		v.yorp.SetClip("die")
		v.yorp.Update(dt)
	} else {
		v.deadFor = 0
		if v.rig == nil {
			// Fallback for assets without a usable rig.
			v.yorp.ClearLocalPose()
			if speed > 0.35 {
				v.yorp.SetPaused(false)
				v.yorp.SetClip("walk")
				v.yorp.SetSpeed(1.6)
			} else {
				v.yorp.SetClip("think")
				v.yorp.SetPaused(false)
				v.yorp.SetSpeed(1.0)
			}
			v.yorp.Update(dt)
		} else if a.HitFlash > 0 {
			v.yorp.ClearLocalPose()
			v.rig.Update(dt, animations.LocomotionInput{})
			v.yorp.SetPaused(false)
			v.yorp.SetClip("conk")
			v.yorp.SetSpeed(1.0)
			v.yorp.Update(dt)
		} else {
			v.rig.Update(dt, animations.LocomotionInput{Speed: speed, Airborne: !a.Grounded})
			var base []maths.Transform
			if speed <= 0.25 {
				base = arenaIdleBase(v, dt)
			}
			v.yorp.SetLocalPose(v.rig.Evaluate(base))
			v.yorp.Update(dt)
		}
	}
	flash := float32(0)
	if a.Alive && a.HitFlash > 0 {
		flash = clamp(a.HitFlash/0.16, 0, 1)
	}
	v.yorp.SetFlash(flash)
	rot := maths.QFromAxisAngle(maths.V3(0, 1, 0), -a.Yaw)
	model := maths.M4Translate(a.Position.Add(maths.V3(0, offsetY, 0))).
		Mul(maths.M4Rotation(rot)).
		Mul(maths.M4Scale(maths.V3(scale, scale, scale)))
	v.yorp.SetTransform(model)
}

func updateKeenVisual(v *arenaVisual, scale, offsetY, dt float32) {
	a := v.actor
	speed := float32(math.Sqrt(float64(a.Velocity.X*a.Velocity.X + a.Velocity.Z*a.Velocity.Z)))
	if !a.Alive {
		v.deadFor += dt
		v.keen.ClearLocalPose()
		v.keen.SetPaused(false)
		v.keen.SetClip("die")
		v.keen.Update(dt)
	} else {
		v.deadFor = 0
		if v.rig == nil {
			v.keen.ClearLocalPose()
			switch {
			case !a.Grounded:
				v.keen.SetPaused(false)
				v.keen.SetClip("jump")
			case speed > 0.35:
				v.keen.SetPaused(false)
				v.keen.SetClip("walk")
			default:
				v.keen.SetClip("walk")
				v.keen.SetPaused(true)
			}
		} else {
			// Local forward is model -Z rotated by yaw.
			fwdX := float32(math.Sin(float64(a.Yaw)))
			fwdZ := -float32(math.Cos(float64(a.Yaw)))
			forward := a.Velocity.X*fwdX + a.Velocity.Z*fwdZ
			v.rig.Update(dt, animations.LocomotionInput{
				Speed: speed, ForwardSpeed: forward,
				Airborne: !a.Grounded, VerticalVelocity: a.Velocity.Y,
				Holding: true, AimPitch: a.Pitch,
			})
			v.keen.SetLocalPose(v.rig.Evaluate(nil))
		}
		v.keen.SetHeadPitch(clamp(-a.Pitch, -0.7, 0.7))
		v.keen.Update(dt)
	}
	flash := float32(0)
	if a.Alive && a.HitFlash > 0 {
		flash = clamp(a.HitFlash/0.16, 0, 1)
	}
	v.keen.SetFlash(flash)
	rot := maths.QFromAxisAngle(maths.V3(0, 1, 0), -a.Yaw)
	model := maths.M4Translate(a.Position.Add(maths.V3(0, offsetY, 0))).
		Mul(maths.M4Rotation(rot)).
		Mul(maths.M4Scale(maths.V3(scale, scale, scale)))
	v.keen.SetTransform(model)
	if v.gun != nil {
		if !a.Alive {
			v.gun.SetTransform(maths.M4Scale(maths.Vec3{}))
		} else if hand, ok := v.keen.BoneModelPosition("HandR"); ok {
			handWorld := model.TransformPoint(hand)
			aim := session.AimDirection(a.Yaw, a.Pitch)
			right := aim.Cross(maths.V3(0, 1, 0))
			if right.LengthSquared() < 1e-6 {
				right = maths.V3(1, 0, 0)
			}
			right = right.Normalize()
			gunPos := handWorld.Add(aim.Scale(0.10)).Add(right.Scale(-0.035))
			v.gun.SetTransform(maths.M4Translate(gunPos).
				Mul(maths.M4Rotation(quatFromForward(aim))).
				Mul(maths.M4Scale(maths.V3(0.45, 0.45, 0.45))))
		}
	}
}

func updateGargVisual(v *arenaVisual, p gargVisualParams, dt float32) {
	a := v.actor
	speed := float32(math.Sqrt(float64(a.Velocity.X*a.Velocity.X + a.Velocity.Z*a.Velocity.Z)))
	if !a.Alive {
		v.deadFor += dt
		v.garg.ClearLocalPose()
		if v.deadFor > 0.34 {
			v.garg.SetClip("dead")
		} else {
			v.garg.SetClip("die")
		}
		v.garg.Update(dt)
	} else {
		v.deadFor = 0
		if v.rig == nil {
			v.garg.ClearLocalPose()
			clip := "think"
			switch {
			case a.Charge == session.ChargeWindup:
				clip = "think"
				v.garg.SetSpeed(2.4)
			case a.Charge == session.ChargeDashing:
				clip = "run"
				v.garg.SetSpeed(2.0)
			case speed > 0.4:
				clip = "walk"
				v.garg.SetSpeed(1.6)
			default:
				clip = "think"
				v.garg.SetSpeed(1.0)
			}
			v.garg.SetClip(clip)
			v.garg.Update(dt)
		} else {
			v.rig.Update(dt, animations.LocomotionInput{Speed: speed})
			// Idle keeps the authored think pose as a base; walking lets the
			// procedural body/legs take over completely.
			var base []maths.Transform
			if speed <= 0.25 {
				base = arenaIdleBase(v, dt)
			}
			v.garg.SetLocalPose(v.rig.Evaluate(base))
			v.garg.Update(dt)
		}
	}
	flash := float32(0)
	if a.Alive && a.HitFlash > 0 {
		flash = clamp(a.HitFlash/0.16, 0, 1)
	}
	v.garg.SetFlash(flash)
	rot := maths.QFromAxisAngle(maths.V3(0, 1, 0), -a.Yaw)
	model := maths.M4Translate(a.Position.Add(maths.V3(0, p.offsetY, 0))).
		Mul(maths.M4Rotation(rot)).
		Mul(maths.M4Scale(maths.V3(p.scale, p.scale, p.scale)))
	v.garg.SetTransform(model)
}

func (g *gameRuntime) updateArenaTitle(level *levels.Level, sim *session.Session, human *session.Actor, hud arenaHudState) {
	hp := 0
	ammo := 0
	state := ""
	if human != nil {
		hp = human.Health
		ammo = human.Magazine
		if !human.Alive {
			state = fmt.Sprintf(" | DEAD %.1fs", human.RespawnTimer)
		} else if human.Reloading {
			state = " | RELOADING"
		}
	}
	extra := ""
	if hud.lastMessageTTL > 0 && hud.lastMessage != "" {
		extra = " | " + hud.lastMessage
	}
	g.window.SetTitle(fmt.Sprintf("GoKeen Arena | HP %d | Ammo %d | Keen %d : %d Alien%s%s",
		hp, ammo, sim.Score(session.TeamKeen), sim.Score(session.TeamAlien), state, extra))
}
