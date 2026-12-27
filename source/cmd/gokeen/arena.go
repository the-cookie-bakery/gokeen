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
	actor          *session.Actor
	yorp           *vulkan.SkinnedInstance
	garg           *vulkan.SkinnedInstance
	vorticon       *vulkan.SkinnedInstance
	keen           *vulkan.SkinnedInstance
	gun            *vulkan.MeshInstance
	portalOnly     bool
	rig            *animations.LocomotionRig
	rigSkeleton    *animations.Skeleton
	rigClip        *animations.Clip
	deathClip      *animations.Clip
	rigTime        float32
	deadFor        float32
	dieDuration    float32
	deadExploded   bool
	explodePending bool

	// Event-driven animation impulses and presentation state.
	hitTtl            float32
	hitDir            maths.Vec3
	fireTtl           float32
	attackTtl         float32
	eyeImpulsePending bool
	zapTTL            float32
	zapPhase          float32
	zapSeed           uint64
	zapSeedSet        bool
	dissolve          float32
	mouthOpen         float32
	deathReady        bool
	deathSeed         uint64
	deathAxis         maths.Vec3
	deathStagger      float32
	deathFallDur      float32
	deathBounce       float32
	splatterStarted   bool
	splatterFor       float32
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

	// Post-processing screen feedback timers.
	damageTTL     float32
	shockTTL      float32
	shockDuration float32
	shockStrength float32
	shockRadius   float32
	shockCenter   maths.Vec3
	flash         float32
	fade          float32
}

func (g *gameRuntime) playArena(id levels.LevelID) (next string, quit bool, err error) {
	return g.playArenaSession(id, []session.PlayerConfig{{Name: "Player", Team: session.TeamKeen}}, nil)
}

func (g *gameRuntime) playArenaHost(id levels.LevelID, hostNet *netplay.Host, players []session.PlayerConfig) (next string, quit bool, err error) {
	return g.playArenaSession(id, players, hostNet)
}

// playArenaSession runs a first-person session level and follows door
// transitions to subsequent levels until the player leaves or a campaign ends.
func (g *gameRuntime) playArenaSession(id levels.LevelID, players []session.PlayerConfig, hostNet *netplay.Host) (next string, quit bool, err error) {
	current := id
	entrySpawn := ""
	for {
		level, _, lerr := g.library.Load(current)
		if lerr != nil {
			return "", false, fmt.Errorf("load level %q: %w", current, lerr)
		}
		next, quit, err = g.playArenaLevel(level, players, hostNet, entrySpawn)
		if err != nil || quit {
			return next, quit, err
		}
		if next == "" || next == menuSentinel {
			return next, false, nil
		}
		entrySpawn = g.pendingSpawn
		g.pendingSpawn = ""
		current = levels.LevelID(next)
	}
}

func (g *gameRuntime) playArenaLevel(level *levels.Level, players []session.PlayerConfig, hostNet *netplay.Host, entrySpawn string) (next string, quit bool, err error) {
	world, err := session.WorldFromLevel(g.store, level)
	if err != nil {
		return "", false, fmt.Errorf("build arena collision: %w", err)
	}
	cfg := session.Config{
		Players:       players,
		YorpCount:     g.cfg.yorpCount,
		GargCount:     g.cfg.gargCount,
		VorticonCount: g.cfg.vorticonCount,
		EntrySpawn:    entrySpawn,
	}
	if hostNet != nil {
		settings := hostNet.Lobby().Settings
		cfg.YorpCount = settings.YorpCount
		cfg.GargCount = settings.GargCount
		cfg.VorticonCount = 0
		cfg.ScoreLimit = settings.ScoreLimit
	} else if level.ID != "arena" {
		// Authored levels control alien populations through their spawn
		// markers: each yorp_spawn/garg_spawn/vorticon_spawn marker adds one alien.
		cfg.YorpCount = 0
		cfg.GargCount = 0
		cfg.VorticonCount = 0
		for _, e := range level.Entities {
			switch e.Type {
			case "yorp_spawn":
				cfg.YorpCount++
			case "garg_spawn":
				cfg.GargCount++
			case "vorticon_spawn":
				cfg.VorticonCount++
			}
		}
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
	mechVisuals, err := setupMechanicsVisuals(g, sim.Elevators(), sim.Doors())
	if err != nil {
		return "", false, err
	}

	visuals := make([]*arenaVisual, 0, len(sim.Actors()))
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
	keenClips := map[string]animations.ClipID{
		"walk": "shared/clip/character/keen_walk", "shoot": "shared/clip/character/keen_shoot",
		"jump": "shared/clip/character/keen_jump", "die": "shared/clip/character/keen_die",
	}
	for _, a := range sim.Actors() {
		v := &arenaVisual{actor: a}
		switch a.Kind {
		case session.KindKeen:
			localPortal := a.Owner == 0
			inst, err := g.renderer.AddSkinnedInstance(g.store, "shared/mesh/character/keen_skinned", keenClips)
			if err != nil {
				return "", false, fmt.Errorf("add keen visual: %w", err)
			}
			inst.SetClip("walk")
			inst.SetPaused(true)
			inst.SetPortalOnly(localPortal)
			v.keen = inst
			v.portalOnly = localPortal
			attachArenaRig(g.store, v, "shared/mesh/character/keen_skinned", keenRigSpec(keenScale), "")
			gunInst, err := g.renderer.AddMeshInstance(g.store, "shared/mesh/item/gun")
			if err != nil {
				return "", false, fmt.Errorf("add keen gun visual: %w", err)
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
				return "", false, fmt.Errorf("add yorp visual: %w", err)
			}
			inst.SetClip("walk")
			inst.SetPaused(true)
			v.yorp = inst
			v.dieDuration = alienDeathDuration(g.store, session.KindYorp)
			attachArenaRig(g.store, v, "shared/mesh/enemy/yorp", yorpRigSpec(yorpScale), "shared/clip/enemy/yorp_think")
		case session.KindGarg:
			inst, err := g.renderer.AddSkinnedInstance(g.store, "shared/mesh/enemy/garg", map[string]animations.ClipID{
				"think": "shared/clip/enemy/garg_think",
				"walk":  "shared/clip/enemy/garg_walk",
				"run":   "shared/clip/enemy/garg_run",
				"die":   "shared/clip/enemy/garg_die",
				"dead":  "shared/clip/enemy/garg_dead",
			})
			if err != nil {
				return "", false, fmt.Errorf("add garg visual: %w", err)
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
				return "", false, fmt.Errorf("add vorticon visual: %w", err)
			}
			inst.SetClip("idle")
			v.vorticon = inst
			attachArenaRig(g.store, v, "shared/mesh/enemy/vorticon", vorticonRigSpec(vorticonScale), "shared/clip/enemy/vorticon_idle")
		}
		visuals = append(visuals, v)
	}

	// First-person viewmodel and a small tracer pool. The crosshair and HUD are
	// drawn by the 2D UI pipeline.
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
	actorLookup := func(id session.ActorID) *session.Actor { return sim.Actor(id) }
	defer g.stopArenaAmbience()
	g.startArenaAmbience()
	g.updateAudioListener(level.Spawn.Position.Vector().Add(maths.V3(0, 2.75, 0)), session.AimDirection(hud.viewYaw, hud.viewPitch))
	fxSys := fx.NewSystem(0xC0FFEE)
	vm := newViewmodelState()
	var lastGrounded bool
	var lastFallSpeed float32
	var moteTimer float32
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
			g.window.SetCursorVisible(true)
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
				if g.inPlaytest {
					return menuSentinel, false, nil
				}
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
			for _, ev := range events {
				if ev.Actor == localID && ev.Type == session.EventShot {
					vm.Kick()
				}
				if ev.Actor == localID && ev.Type == session.EventRespawn {
					vm.Reset()
				}
				for _, v := range visuals {
					v.handleEvent(ev, localID)
				}
			}
			handleArenaEvents(events, &hud, tracers, human)
			g.handleArenaAudioEvents(events, localID, 0, kindLookup)
			g.handleArenaFX(fxSys, world, events, localID, kindLookup)
			if tr := sim.TakeTransition(); tr != nil && hostNet == nil {
				g.stopArenaAmbience()
				if tr.Done {
					if g.inPlaytest {
						return menuSentinel, false, nil
					}
					if g.cfg.menu {
						g.lastMenuMessage = "Level complete"
						return menuSentinel, false, nil
					}
					return "", true, nil
				}
				if g.inPlaytest {
					g.lastMenuMessage = "Playtest reached door to " + tr.Level
					return menuSentinel, false, nil
				}
				g.pendingSpawn = tr.Spawn
				return tr.Level, false, nil
			}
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
		vm.Update(dt, viewmodelInputFrom(human, &hud))
		fxSys.ClearBlobShadows()
		for _, v := range visuals {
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
			vp := proj.Mul(view)
			g.renderer.SetCamera(vp, eye)
			g.renderer.SetClipPlanes(0.05, 250)
			g.renderer.SetScreenFX(arenaScreenFX(&hud, human, vp))
			g.updateAudioListener(eye, aim)
			camUp := right.Cross(aim).Normalize()
			if camUp.LengthSquared() < 1e-6 {
				camUp = up
			}
			fxSys.Build(eye, right, camUp)
			fxSys.BuildBlood(eye, right, camUp)
			g.renderer.SetFX(fxSys.Additive, fxSys.Alpha)
			g.renderer.SetBlood(fxSys.Blood)
			updateMechanicsVisuals(g, sim.Elevators(), sim.Doors(), eye, aim, camUp, w, h, mechVisuals, fxSys)

			if human.Alive {
				gunInst.SetTransform(vm.Transform(eye, aim, right, camUp))
			} else {
				gunInst.SetTransform(maths.M4Scale(maths.Vec3{}))
			}
		} else {
			gunInst.SetTransform(maths.M4Scale(maths.Vec3{}))
			g.renderer.SetFX(nil, nil)
			g.renderer.SetBlood(nil)
			g.renderer.SetPortalFrame(vulkan.PortalFrame{}, nil)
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

// arenaScreenFX converts HUD feedback timers into composite post effects.
func arenaScreenFX(hud *arenaHudState, human *session.Actor, vp maths.Mat4) vulkan.ScreenFX {
	var out vulkan.ScreenFX
	if hud == nil {
		return out
	}
	out.Damage = clamp01f(hud.damageTTL / 0.45)
	out.Flash = clamp01f(hud.flash)
	out.Fade = clamp01f(hud.fade)
	if human != nil && human.Alive && human.MaxHealth > 0 {
		frac := float32(human.Health) / float32(human.MaxHealth)
		if frac < 0.35 {
			out.LowHealth = clamp01f((0.35 - frac) / 0.35)
		}
	}
	if hud.shockTTL > 0 && hud.shockDuration > 0 {
		ndc := vp.TransformPoint(hud.shockCenter)
		u := ndc.X*0.5 + 0.5
		v := ndc.Y*0.5 + 0.5
		if u > -0.25 && u < 1.25 && v > -0.25 && v < 1.25 {
			out.ShockCenter = [2]float32{u, v}
			out.ShockRadius = hud.shockRadius
			out.ShockStrength = clamp01f(hud.shockTTL/hud.shockDuration) * hud.shockStrength
		}
	}
	return out
}

func handleArenaEvents(events []session.Event, hud *arenaHudState, tracers []tracerEffect, human *session.Actor) {
	for _, ev := range events {
		switch ev.Type {
		case session.EventShot:
			hud.recoilTTL = 0.08
		case session.EventHit:
			if human != nil && ev.Target == human.ID {
				hud.damageTTL = 0.45
			}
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
		case session.EventChargeImpact:
			hud.shockTTL = 0.3
			hud.shockDuration = 0.3
			hud.shockStrength = 1.0
			hud.shockRadius = 0.28
			hud.shockCenter = ev.Point
		case session.EventReloadStart:
			if human != nil && ev.Actor == human.ID {
				hud.lastMessage = "RELOADING"
				hud.lastMessageTTL = 0.8
			}
		case session.EventTeleport:
			if human != nil && ev.Actor == human.ID {
				if ev.Direction.LengthSquared() > 1e-6 {
					hud.viewYaw = session.YawFromDirection(ev.Direction)
				}
				hud.viewPitch = 0
				hud.lastMessage = "TRANSPORTED"
				hud.lastMessageTTL = 0.8
				hud.flash = 0.35
			}
		case session.EventRespawn:
			if human != nil && ev.Actor == human.ID {
				hud.viewYaw = 0
				hud.viewPitch = 0
				hud.lastMessage = "RESPAWNED"
				hud.lastMessageTTL = 1.0
				hud.flash = 0.55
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

func updateYorpVisual(v *arenaVisual, scale, offsetY, dt float32, lookup func(session.ActorID) *session.Actor) {
	v.tickImpulses(dt)
	a := v.actor
	speed := float32(math.Sqrt(float64(a.Velocity.X*a.Velocity.X + a.Velocity.Z*a.Velocity.Z)))
	if !a.Alive {
		if v.deadFor == 0 {
			v.beginEnemyDeath()
		}
		v.deadFor += dt
		if !v.deadExploded {
			if !v.updateEnemyDeath(v.yorp, dt) {
				if v.deadFor == dt {
					v.yorp.ClearLocalPose()
					v.yorp.SetPaused(false)
					v.yorp.SetClip("die")
				}
				v.yorp.Update(dt)
			}
		} else {
			v.yorp.Update(dt)
		}
	} else {
		v.deadFor = 0
		v.deadExploded = false
		v.explodePending = false
		v.deathReady, v.splatterStarted, v.splatterFor, v.dissolve = false, false, 0, 0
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
		} else {
			lookDir, lookTarget, lookWeight := focusLookInput(a, lookup, scale, offsetY)
			v.rig.Update(dt, animations.LocomotionInput{
				Speed: speed, Airborne: !a.Grounded,
				LookDir: lookDir, LookWeight: lookWeight,
				LookTargetLocal: lookTarget, HasLookTarget: lookWeight > 0,
			})
			if v.eyeImpulsePending && v.hitTtl > 0 {
				dirLocal := worldToActorLocal(a, v.hitDir)
				v.rig.ImpulseEyes(1.1, dirLocal.X*1.8)
				v.eyeImpulsePending = false
			}
			var base []maths.Transform
			if speed <= 0.25 {
				base = arenaIdleBase(v, dt)
			}
			local := v.rig.Evaluate(base)
			v.applyFlinch(local, "pelvis", 0.9)
			if v.attackTtl > 0 {
				amt := clamp(v.attackTtl/0.24, 0, 1)
				applyBodyPoseOffset(local, v.rigSkeleton, "pelvis", 0.22*amt*actorForwardSign(a.Kind), 0, 0, v.rigModelUnits(-0.015*amt))
			}
			v.applyZapConvulsion(local)
			v.yorp.SetLocalPose(local)
			v.yorp.Update(dt)
		}
	}
	v.applyZapState(v.yorp)
	if v.deadExploded {
		v.yorp.SetTransform(maths.M4Scale(maths.Vec3{}))
	} else {
		rot := actorVisualRotation(a)
		model := maths.M4Translate(a.Position.Add(maths.V3(0, offsetY, 0))).
			Mul(maths.M4Rotation(rot)).
			Mul(maths.M4Scale(maths.V3(scale, scale, scale)))
		v.yorp.SetTransform(model)
	}
}

func updateKeenVisual(v *arenaVisual, scale, offsetY, dt float32) {
	v.tickImpulses(dt)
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
				FireKick: clamp(v.fireTtl/0.16, 0, 1),
			})
			local := v.rig.Evaluate(nil)
			v.applyFlinch(local, "ShoulderC", 1.0)
			v.keen.SetLocalPose(local)
		}
		v.keen.SetHeadPitch(clamp(-a.Pitch, -0.7, 0.7))
		v.keen.Update(dt)
	}
	flash := float32(0)
	if a.Alive && a.HitFlash > 0 {
		flash = clamp(a.HitFlash/0.16, 0, 1)
	}
	v.keen.SetFlash(flash)
	rot := actorVisualRotation(a)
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
			kick := clamp(v.fireTtl/0.16, 0, 1)
			gunPos := handWorld.Add(aim.Scale(0.10 - 0.07*kick)).Add(right.Scale(-0.035))
			gunRot := quatFromForward(aim).Mul(maths.QFromAxisAngle(maths.V3(1, 0, 0), -0.16*kick))
			v.gun.SetTransform(maths.M4Translate(gunPos).
				Mul(maths.M4Rotation(gunRot)).
				Mul(maths.M4Scale(maths.V3(0.45, 0.45, 0.45))))
		}
	}
}

func updateVorticonVisual(v *arenaVisual, scale, offsetY, dt float32, lookup func(session.ActorID) *session.Actor) {
	v.tickImpulses(dt)
	a := v.actor
	speed := float32(math.Sqrt(float64(a.Velocity.X*a.Velocity.X + a.Velocity.Z*a.Velocity.Z)))
	if !a.Alive {
		if v.deadFor == 0 {
			v.beginEnemyDeath()
		}
		v.deadFor += dt
		if !v.deadExploded {
			if !v.updateEnemyDeath(v.vorticon, dt) {
				if v.deadFor == dt {
					v.vorticon.ClearLocalPose()
					v.vorticon.SetPaused(false)
					v.vorticon.SetClip("die")
				}
				v.vorticon.Update(dt)
			}
		} else {
			v.vorticon.Update(dt)
		}
	} else {
		v.deadFor = 0
		v.deadExploded = false
		v.explodePending = false
		v.deathReady, v.splatterStarted, v.splatterFor, v.dissolve = false, false, 0, 0
		if v.rig == nil {
			v.vorticon.ClearLocalPose()
			if speed > 0.35 {
				v.vorticon.SetPaused(false)
				v.vorticon.SetClip("walk")
				v.vorticon.SetSpeed(1.6)
			} else {
				v.vorticon.SetPaused(false)
				v.vorticon.SetClip("idle")
				v.vorticon.SetSpeed(1.0)
			}
			v.vorticon.Update(dt)
		} else {
			lookDir, lookTarget, lookWeight := focusLookInput(a, lookup, scale, offsetY)
			v.rig.Update(dt, animations.LocomotionInput{
				Speed: speed, Airborne: !a.Grounded,
				LookDir: lookDir, LookWeight: lookWeight,
				LookTargetLocal: lookTarget, HasLookTarget: lookWeight > 0,
			})
			var base []maths.Transform
			if speed <= 0.25 {
				base = arenaIdleBase(v, dt)
			}
			local := v.rig.Evaluate(base)
			v.applyFlinch(local, "pelvis", 0.6)
			if v.fireTtl > 0 {
				amt := clamp(v.fireTtl/0.16, 0, 1)
				applyBodyPoseOffset(local, v.rigSkeleton, "spine_02", -0.11*amt, 0, 0, v.rigModelUnits(0.003*amt))
				applyBodyPoseOffset(local, v.rigSkeleton, "upper_arm_r", 0.16*amt, 0, 0, 0)
			}
			v.applyZapConvulsion(local)
			v.vorticon.SetLocalPose(local)
			v.vorticon.Update(dt)
		}
	}
	v.applyZapState(v.vorticon)
	if v.deadExploded {
		v.vorticon.SetTransform(maths.M4Scale(maths.Vec3{}))
	} else {
		rot := actorVisualRotation(a)
		model := maths.M4Translate(a.Position.Add(maths.V3(0, offsetY, 0))).
			Mul(maths.M4Rotation(rot)).
			Mul(maths.M4Scale(maths.V3(scale, scale, scale)))
		v.vorticon.SetTransform(model)
	}
}

func updateGargVisual(v *arenaVisual, p gargVisualParams, dt float32, lookup func(session.ActorID) *session.Actor) {
	v.tickImpulses(dt)
	a := v.actor
	speed := float32(math.Sqrt(float64(a.Velocity.X*a.Velocity.X + a.Velocity.Z*a.Velocity.Z)))
	if !a.Alive {
		if v.deadFor == 0 {
			v.beginEnemyDeath()
		}
		v.deadFor += dt
		if !v.deadExploded {
			if !v.updateEnemyDeath(v.garg, dt) {
				if v.deadFor == dt {
					v.garg.ClearLocalPose()
					v.garg.SetPaused(false)
					v.garg.SetClip("die")
				}
				v.garg.Update(dt)
			}
		} else {
			v.garg.Update(dt)
		}
	} else {
		v.deadFor = 0
		v.deadExploded = false
		v.explodePending = false
		v.deathReady, v.splatterStarted, v.splatterFor, v.dissolve = false, false, 0, 0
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
			lookDir, lookTarget, lookWeight := focusLookInput(a, lookup, p.scale, p.offsetY)
			v.rig.Update(dt, animations.LocomotionInput{
				Speed: speed, LookDir: lookDir, LookWeight: lookWeight,
				LookTargetLocal: lookTarget, HasLookTarget: lookWeight > 0,
			})
			// Idle keeps the authored think pose as a base; walking lets the
			// procedural body/legs take over completely.
			var base []maths.Transform
			if speed <= 0.25 {
				base = arenaIdleBase(v, dt)
			}
			local := v.rig.Evaluate(base)
			v.applyFlinch(local, "pelvis", 1.2)
			frontSign := actorForwardSign(a.Kind)
			switch a.Charge {
			case session.ChargeWindup:
				// Coil down and forward before the dash.
				applyBodyPoseOffset(local, v.rigSkeleton, "pelvis", 0.16*frontSign, 0, 0, v.rigModelUnits(-0.023))
			case session.ChargeDashing:
				applyBodyPoseOffset(local, v.rigSkeleton, "pelvis", -0.22*frontSign, 0, 0, v.rigModelUnits(-0.004))
			case session.ChargeRecover:
				applyBodyPoseOffset(local, v.rigSkeleton, "pelvis", 0.12*frontSign, 0, 0, v.rigModelUnits(-0.012))
			}
			if v.attackTtl > 0 {
				amt := clamp(v.attackTtl/0.24, 0, 1)
				applyBodyPoseOffset(local, v.rigSkeleton, "pelvis", -0.18*amt*frontSign, 0, 0, v.rigModelUnits(0.003*amt))
			}
			v.applyGargMouth(local, a, lookup, dt)
			v.applyZapConvulsion(local)
			v.garg.SetLocalPose(local)
			v.garg.Update(dt)
		}
	}
	v.applyZapState(v.garg)
	if v.deadExploded {
		v.garg.SetTransform(maths.M4Scale(maths.Vec3{}))
	} else {
		rot := actorVisualRotation(a)
		model := maths.M4Translate(a.Position.Add(maths.V3(0, p.offsetY, 0))).
			Mul(maths.M4Rotation(rot)).
			Mul(maths.M4Scale(maths.V3(p.scale, p.scale, p.scale)))
		v.garg.SetTransform(model)
	}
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
