package arena

import engcamera "gokeen/engine/camera"
import "gokeen/engine/fx"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"
import "gokeen/engine/renderers/vulkan"
import "gokeen/engine/runtime"
import "gokeen/engine/ui"
import "gokeen/game/netplay"
import "gokeen/game/presentation"
import arenaPres "gokeen/game/presentation/arena"
import gamehud "gokeen/game/presentation/hud"
import gameui "gokeen/game/presentation/ui"
import "gokeen/game/presentation/viewmodel"
import "gokeen/game/session"
import "gokeen/levels"
import "fmt"
import "math"

func newLevelSession(host Host, level *levels.Level, players []session.PlayerConfig, host_net *netplay.Host, entry_spawn string) (*arenaLevelSession, error) {

	if host_net != nil && unsupportedNetworkedElder(level) {
		// Elder debts and harness overlays are not yet part of the LAN snapshot
		// protocol. Refuse the level rather than silently desynchronizing clients.
		return nil, fmt.Errorf("arena.NewLevelSession: vorticon_elder_spawn is not yet supported in networked sessions")
	}
	store := host.Store()
	renderer := host.Renderer()
	world, err := session.WorldFromLevel(store, level)
	if err == nil {

		yorps, gargs := host.BotCounts()
		cfg := sessionConfigForLevel(level, players, host_net, entry_spawn, yorps, gargs)
		sim, err := session.NewFromLevel(level, world, cfg)
		if err == nil {

			elderRuntime, elderErr := setupElderRuntime(store, host.Library().Resolver, host.Library().Registry, sim, level, host_net != nil)
			if elderErr != nil {
				return nil, elderErr
			}
			if campaign_state := host.Campaign(); campaign_state != nil && host.InPlaytest() == false && level.EffectiveMode() == levels.ModeCampaign {

				campaign_state.StartLevel(string(level.ID))
				campaign_state.ApplyToSession(sim)

			}
			if ships, err := presentation.UploadLevelScene(renderer, store, level); err == nil {

				mech_visuals, err := arenaPres.SetupMechanics(renderer, store, sim.Elevators(), sim.Doors(), sim.KeyDoors(), sim.Pickups())
				if err == nil {

					scales := arenaPres.NewScales(store)
					initial_mode := arenaPres.InitialCameraMode(level)
					visuals := make([]*arenaPres.Visual, 0, len(sim.Actors()))
					var local_visual *arenaPres.Visual
					for _, a := range sim.Actors() {

						local_portal := a.Kind == session.KindKeen && a.Owner == 0 && initial_mode == engcamera.ModeFirstPerson
						v, err := arenaPres.NewVisual(store, renderer, a, local_portal, scales)
						if err == nil {

							if a.Kind == session.KindKeen && a.Owner == 0 {
								local_visual = v
							}
							visuals = append(visuals, v)

						} else {
							return nil, err
						}

					}
					showcases := make([]*arenaPres.ShowcaseVisual, 0)
					showcaseIDs := make(map[string]bool)
					for _, entity := range level.Entities {

						if entity.Type != "showcase" {
							continue
						}
						props, props_err := levels.DecodeEntityProps[levels.ShowcaseProps](entity)
						if props_err == nil {

							kind, kind_ok := showcaseActorKind(props.Kind)
							if kind_ok == false {
								return nil, fmt.Errorf("arena.NewLevelSession: Showcase %q has unknown kind %q", entity.ID, props.Kind)
							}
							state := props.State
							if state == "" {
								state = levels.DefaultShowcaseState(props.Kind)
							}
							rot := entity.Transform.Rotation.Quaternion()
							forward := rot.Rotate(maths.V3(0, 0, -1))
							yaw := float32(math.Atan2(float64(forward.X), float64(-forward.Z)))
							showcase, showcase_err := arenaPres.NewShowcaseVisual(store, renderer, scales, arenaPres.ShowcaseSpec{
								Kind: kind, State: state, Position: entity.Transform.Position.Vector(),
								Yaw: yaw, Phase: props.Phase,
							})
							if showcase_err == nil {

								showcases = append(showcases, showcase)
								showcaseIDs[entity.ID] = true

							} else {
								return nil, fmt.Errorf("arena.NewLevelSession: Showcase %q: %w", entity.ID, showcase_err)
							}

						} else {
							return nil, fmt.Errorf("arena.NewLevelSession: Showcase %q: %w", entity.ID, props_err)
						}

					}
					sign_instances, sign_err := addShowcaseSigns(renderer, store, level)
					if sign_err != nil {
						return nil, sign_err
					}
					gun_inst, err := arenaPres.NewViewmodelGun(renderer, store)
					if err == nil {

						gun_inst.SetOverlay(true)
						tracers, err := arenaPres.NewTracers(renderer, store, 24)
						if err == nil {

							hud_state := arenaPres.NewHUD(level)
							human := sim.ActorByOwner(0)
							var localID session.ActorID
							if human != nil {

								hud_state.ViewPitch = 0
								localID = human.ID

							}
							camera_rig := arenaPres.NewCamera(level, sim.World, sim, initial_mode)
							kind_lookup := func(id session.ActorID) session.ActorKind {

								if a := sim.Actor(id); a == nil {
									return 0
								} else {
									return a.Kind
								}

							}
							actor_lookup := func(id session.ActorID) *session.Actor { return sim.Actor(id) }
							audio_director := arenaPres.NewAudio(host.Audio())
							audio_director.StartArenaAmbience()
							angles := arenaPres.SpawnAnglesFor(level)
							audio_director.UpdateAudioListener(level.Spawn.Position.Vector().Add(maths.V3(0, 1.49, 0)), session.AimDirection(angles.Yaw, 0))
							fx_sys := fx.NewSystem(0xC0FFEE)
							vm := viewmodel.NewState()
							scene := &arenaLevelSession{
								host: host, level: level, hostNet: host_net, elderRuntime: elderRuntime,
								sim: sim, world: world, mechVisuals: mech_visuals,
								ships: ships, visuals: visuals, showcases: showcases, showcaseSigns: sign_instances, showcaseIDs: showcaseIDs, elderSeen: make(map[string]bool), localVisual: local_visual, gunInst: gun_inst, tracers: tracers,
								hud: hud_state, human: human, localID: localID, scales: scales,
								camera: camera_rig, kindLookup: kind_lookup, actorLookup: actor_lookup,
								fxSys: fx_sys, vm: vm, audio: audio_director,
								keys: make(map[int]bool), mouse: make(map[int]bool),
							}
							scene.configureElderShimmer()
							return scene, nil

						} else {
							return nil, fmt.Errorf("arena.NewLevelSession: Add tracers: %w", err)
						}

					} else {
						return nil, fmt.Errorf("arena.NewLevelSession: Add viewmodel: %w", err)
					}

				} else {
					return nil, err
				}

			} else {
				return nil, fmt.Errorf("arena.NewLevelSession: Upload scene: %w", err)
			}

		} else {
			return nil, fmt.Errorf("arena.NewLevelSession: Create arena session: %w", err)
		}

	} else {
		return nil, fmt.Errorf("arena.NewLevelSession: Build arena collision: %w", err)
	}

}

// arenaLevelSession implements runtime.Scene for solo, host, and playtest
// arena levels. Step owns authoritative simulation; Render owns all
// presentation, FX, camera, and UI work.
type arenaLevelSession struct {
	host             Host
	level            *levels.Level
	hostNet          *netplay.Host
	sim              *session.Session
	elderRuntime     *elderRuntime
	elderRevision    uint64
	elderShimmers    []elderShimmer
	elderShimmerAcc  float32
	elderHandGlowAcc float32
	world            *physics.Mesh
	mechVisuals      *arenaPres.Mechanics
	visuals          []*arenaPres.Visual
	showcases        []*arenaPres.ShowcaseVisual
	showcaseSigns    []*vulkan.MeshInstance
	ships            presentation.Fleet
	showcaseIDs      map[string]bool
	elderSeen        map[string]bool
	inspect          *InspectCamera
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

	if s.paused == false {

		g := s.host
		s.human = s.sim.ActorByOwner(0)
		cmd := session.Command{
			Yaw: s.hud.ViewYaw, Pitch: s.hud.ViewPitch,
			Jump:    s.keys[int(' ')],
			Special: s.keys[1073742048] || s.keys[1073742052],
			Dodge:   s.keys[1073742050] || s.keys[1073742054],
			Fire:    s.keys[int('f')] || s.mouse[1],
			Reload:  s.keys[int('r')],
		}
		if s.human != nil {

			s.camera.UpdateTargets(s.human, s.hud.ViewYaw, s.hud.ViewPitch)
			cam_state := s.camera.Controller.Sample(0)
			aim_dir := cam_state.Target.Sub(cam_state.Eye)
			if aim_dir.LengthSquared() > 1e-8 {

				cmd.HasAimRay = true
				cmd.AimOrigin = cam_state.Eye
				cmd.AimDirection = aim_dir.Normalize()

			}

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

			s.localVisual.NoteKeenInput(cmd)
			s.sim.SetCommand(0, cmd)

		} else {
			s.sim.SetCommand(0, session.Command{})
		}
		events := s.sim.Step(dt)
		if s.elderRuntime != nil {
			if s.elderRuntime.agent != nil {
				s.elderRuntime.agent.Update()
			}
			if s.elderRuntime.conjurer != nil {
				s.elderRuntime.conjurer.Update()
			}
			revision := uint64(s.elderRuntime.adapter.World().Revision())
			if revision != s.elderRevision {
				if err := s.reconcileElderOverlay(); err != nil {
					return err
				}
			}
			s.updateElderShimmer(dt)
			s.updateElderHandGlow(dt)
		}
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
		muzzles := arenaPres.MuzzleResolver{
			VisualOf: func(id session.ActorID) *arenaPres.Visual {

				for _, v := range s.visuals {
					if v.ActorRef() != nil && v.ActorRef().ID == id {
						return v
					}
				}
				return nil

			},
		}
		arenaPres.HandleFX(s.fxSys, s.world, events, s.localID, s.kindLookup, muzzles, g.Settings().Gore)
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

	} else {
		return nil
	}

}

// Render updates presentation state and draws the arena frame.
func (s *arenaLevelSession) Render(alpha float32, dt float32) error {

	_ = alpha
	if dt > 0.1 {
		dt = 0.1
	}
	if s.paused == false {

		g := s.host
		s.fxSys.Update(dt)
		s.ships.Update(s.fxSys, dt)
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
			if v.TakeExplosion() == true {
				arenaPres.SpawnAlienExplosion(s.fxSys, s.world, v.ActorRef(), g.Settings().Gore)
			}
			if v.IsPortalOnly() == false {
				arenaPres.AddActorBlobShadow(g.Renderer(), s.fxSys, s.world, v.ActorRef())
			}

		}
		for _, showcase := range s.showcases {

			showcase.Update(dt)
			if showcase.Visual.IsPortalOnly() == false {
				arenaPres.AddActorBlobShadow(g.Renderer(), s.fxSys, s.world, showcase.ActorRef())
			}

		}
		s.updateFeedbackTimers(dt)
		w, h := g.Renderer().Extent()
		s.batch.Reset(float32(w), float32(h))
		if s.human != nil {
			s.camera.UpdateTargets(s.human, s.hud.ViewYaw, s.hud.ViewPitch)
		}
		camera_state := s.camera.Controller.Sample(dt)
		if s.inspect != nil {

			camera_state = engcamera.State{
				Eye: s.inspect.Eye, Target: s.inspect.Target, Up: maths.V3(0, 1, 0),
				Projection: engcamera.Projection{
					Kind: engcamera.ProjectionPerspective, FieldOfView: s.inspect.FOV, Near: 0.05, Far: 250,
				},
			}

		}
		if s.human != nil && w > 0 && h > 0 {

			eye := camera_state.Eye
			aim := camera_state.Forward()
			up := camera_state.Up
			right := aim.Cross(up).Normalize()
			if right.LengthSquared() < 1e-6 {
				right = maths.V3(1, 0, 0)
			}
			vp := camera_state.ViewProjection(float32(w) / float32(h))
			g.Renderer().SetCamera(vp, eye)
			g.Renderer().SetClipPlanes(camera_state.Projection.Near, camera_state.Projection.Far)
			g.Renderer().SetScreenFX(arenaPres.ScreenFX(&s.hud, s.human, vp))
			s.audio.UpdateAudioListener(eye, aim)
			cam_up := up
			if cam_up.LengthSquared() < 1e-6 {
				cam_up = maths.V3(0, 1, 0)
			}
			arenaPres.UpdateRobotVision(s.fxSys, s.sim.World, s.visuals, s.actorLookup)
			arenaPres.UpdateAlerts(s.fxSys, s.visuals, s.showcases)
			s.fxSys.Build(eye, right, cam_up)
			s.fxSys.BuildBlood(eye, right, cam_up)
			g.Renderer().SetFX(s.fxSys.Additive, s.fxSys.Alpha)
			g.Renderer().SetBlood(s.fxSys.Blood)
			arenaPres.UpdateMechanics(g.Renderer(), s.sim.Elevators(), s.sim.Doors(), s.sim.KeyDoors(), s.sim.Pickups(), eye, aim, cam_up, w, h, s.mechVisuals, s.fxSys, dt)
			show_gun := s.inspect == nil && s.human.Alive && s.camera.Controller.Mode() != engcamera.ModeThirdPerson && s.localVisual != nil
			if show_gun == true {
				if model, ok := s.localVisual.KeenGunModel(); ok == true {
					s.gunInst.SetTransform(model)
				} else {
					show_gun = false
				}
			}
			if show_gun == false {
				s.gunInst.SetTransform(maths.M4Scale(maths.Vec3{}))
			}

		} else {

			s.gunInst.SetTransform(maths.M4Scale(maths.Vec3{}))
			g.Renderer().SetFX(nil, nil)
			g.Renderer().SetBlood(nil)
			g.Renderer().SetPortalFrame(vulkan.PortalFrame{}, nil)

		}
		if s.inspect == nil {

			gamehud.DrawArenaHUD(&s.batch, float32(w), float32(h), s.sim.Score(session.TeamKeen), s.sim.Score(session.TeamAlien), s.sim.Winner(), s.human, s.hud)
			gamehud.DrawObjectives(&s.batch, float32(w), float32(h), s.sim.Objectives())
			g.Renderer().SetUI(s.batch.Vertices)

		} else {
			g.Renderer().SetUI(nil)
		}
		s.checkFrameLimit()
		return nil

	} else {
		return s.renderPaused(dt)
	}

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
	p_eye := s.level.Spawn.Position.Vector().Add(maths.V3(0, 1.49, 0))
	p_aim := session.AimDirection(s.hud.ViewYaw, s.hud.ViewPitch)
	if s.human != nil {
		p_eye = s.human.Eye()
	}
	p_right := p_aim.Cross(maths.V3(0, 1, 0)).Normalize()
	if p_right.LengthSquared() < 1e-6 {
		p_right = maths.V3(1, 0, 0)
	}
	p_up := p_right.Cross(p_aim).Normalize()
	s.fxSys.Build(p_eye, p_right, p_up)
	s.fxSys.BuildBlood(p_eye, p_right, p_up)
	g.Renderer().SetFX(s.fxSys.Additive, s.fxSys.Alpha)
	g.Renderer().SetBlood(s.fxSys.Blood)
	pw, ph := float32(s.pauseInput.Width), float32(s.pauseInput.Height)
	s.batch.Reset(pw, ph)
	gamehud.DrawArenaHUD(&s.batch, pw, ph, s.sim.Score(session.TeamKeen), s.sim.Score(session.TeamAlien), s.sim.Winner(), s.human, s.hud)
	gamehud.DrawObjectives(&s.batch, pw, ph, s.sim.Objectives())
	pause_subtitle := "SOLO PRACTICE - SIMULATION STOPPED"
	if s.hostNet != nil {
		pause_subtitle = "HOSTING LAN GAME - PAUSED FOR ALL PLAYERS"
	}
	gamehud.DrawPauseOverlay(&s.batch, pw, ph, s.pauseSelection, s.pauseInput.MouseX, s.pauseInput.MouseY, pause_subtitle)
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
	if tr.Done == true {

		if g.InPlaytest() == true {

			s.next = MenuSentinel
			s.quit = false

		} else if g.MenuMode() == true {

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
	if g.InPlaytest() == true {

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
	if s.host.AdvanceFrame() == true {

		s.next = ""
		s.quit = true
		s.runtimeStop()

	}

}

// runtimeStop stops the active runtime.
func (s *arenaLevelSession) runtimeStop() {
	if s.loop != nil {
		s.stopLoop()
	}
}
