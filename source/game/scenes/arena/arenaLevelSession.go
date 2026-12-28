package arena

import engcamera "gokeen/engine/camera"
import "gokeen/engine/fx"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"
import "gokeen/engine/renderers/vulkan"
import "gokeen/engine/runtime"
import "gokeen/engine/ui"
import "gokeen/game/harness/elderagent"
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

	if host_net == nil || (unsupportedNetworkedElder(level)) == false {

		store := host.Store()
		renderer := host.Renderer()
		world, err := session.WorldFromLevel(store, level)
		if err == nil {

			yorps, gargs := host.BotCounts()
			cfg := sessionConfigForLevel(level, players, host_net, entry_spawn, yorps, gargs)
			sim, err := session.NewFromLevel(level, world, cfg)
			if err == nil {

				elder_runtime, elder_err := setupElderRuntime(store, host.Library().Resolver, host.Library().Registry, sim, level, host_net != nil)
				if elder_err == nil {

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
							showcase_ids := make(map[string]bool)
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
										showcase_ids[entity.ID] = true

									} else {
										return nil, fmt.Errorf("arena.NewLevelSession: Showcase %q: %w", entity.ID, showcase_err)
									}

								} else {
									return nil, fmt.Errorf("arena.NewLevelSession: Showcase %q: %w", entity.ID, props_err)
								}

							}
							sign_instances, sign_err := addShowcaseSigns(renderer, store, level)
							if sign_err == nil {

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
											host: host, level: level, hostNet: host_net, elderRuntime: elder_runtime,
											sim: sim, world: world, mechVisuals: mech_visuals,
											ships: ships, visuals: visuals, showcases: showcases, showcaseSigns: sign_instances, showcaseIDs: showcase_ids, elderSeen: make(map[string]bool), localVisual: local_visual, gunInst: gun_inst, tracers: tracers,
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
								return nil, sign_err
							}

						} else {
							return nil, err
						}

					} else {
						return nil, fmt.Errorf("arena.NewLevelSession: Upload scene: %w", err)
					}

				} else {
					return nil, elder_err
				}

			} else {
				return nil, fmt.Errorf("arena.NewLevelSession: Create arena session: %w", err)
			}

		} else {
			return nil, fmt.Errorf("arena.NewLevelSession: Build arena collision: %w", err)
		}

	} else {
		// Elder debts and harness overlays are not yet part of the LAN snapshot
		// protocol. Refuse the level rather than silently desynchronizing clients.
		return nil, fmt.Errorf("arena.NewLevelSession: vorticon_elder_spawn is not yet supported in networked sessions")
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
	hazards          arenaPres.HazardEffects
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

	s.host.Renderer().SetHazardEffects(nil, [8][4]float32{})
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
				s.human != nil && ((ev.Type == session.EventKill && ev.Target == s.human.ID) ||
				(ev.Type == session.EventHazard && ev.Actor == s.human.ID)) {

				g.Campaign().LoseLife()
				_ = g.Campaign().Save()
				if g.Campaign().Snapshot().Lives <= 0 {

					g.SetLastMenuMessage("CAMPAIGN FAILED - NO LIVES REMAINING")
					s.next = MenuSentinel
					s.quit = false
					s.stopLoop()
					return nil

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
			s.hazards.Update(g.Renderer(), s.fxSys, s.level, s.visuals, eye, dt)
			s.fxSys.Build(eye, right, cam_up)
			s.fxSys.BuildBlood(eye, right, cam_up)
			g.Renderer().SetFX(s.fxSys.Additive, s.fxSys.Alpha)
			g.Renderer().SetBlood(s.fxSys.Blood)
			arenaPres.UpdateMechanics(g.Renderer(), s.sim.Elevators(), s.sim.Doors(), s.sim.KeyDoors(), s.sim.Pickups(), eye, aim, cam_up, w, h, s.mechVisuals, s.fxSys, dt)
			show_gun := s.inspect == nil && s.human.Alive && s.human.Effect.Kind != session.EffectFrozen && s.camera.Controller.Mode() != engcamera.ModeThirdPerson && s.localVisual != nil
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
			if wave, total, left := s.sim.WaveStatus(); total > 0 {

				label := fmt.Sprintf("WAVE %d / %d    %d REMAINING", wave, total, left)
				if wave == 0 {
					label = "ENTER THE COURTYARD"
				} else if wave > total {
					label = "COMMAND GATE OPEN"
				}
				s.batch.TextCentered(float32(w)/2, float32(h)*.15, 2, label, gameui.Gold)

			} else if s.sim.Rules.AmmoMode == "disabled" {
				s.batch.TextCentered(float32(w)/2, float32(h)*.15, 2, "UNARMED - STAY OUT OF SIGHT", gameui.Gold)
			}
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

// rebuildElderPresentation replaces the rendered scene after a committed
// overlay change. UploadLevelScene resets renderer-owned instances, so every
// live visual that was attached after the initial upload is recreated from the
// authoritative session and effective level.
func (s *arenaLevelSession) rebuildElderPresentation() error {

	renderer := s.host.Renderer()
	store := s.host.Store()
	effective := s.sim.LevelWorld().Level
	ships, err := presentation.UploadLevelScene(renderer, store, effective)
	if err == nil {
		s.ships = ships
	} else {
		return fmt.Errorf("arena.RebuildElderPresentation: %w", err)
	}
	mechanics, err := arenaPres.SetupMechanics(renderer, store, s.sim.Elevators(), s.sim.Doors(), s.sim.KeyDoors(), s.sim.Pickups())
	if err == nil {

		first_person := s.camera != nil && s.camera.Mode() == engcamera.ModeFirstPerson
		visuals := make([]*arenaPres.Visual, 0, len(s.sim.Actors()))
		var local_visual *arenaPres.Visual
		for _, actor := range s.sim.Actors() {

			local_portal := actor.Kind == session.KindKeen && actor.Owner == 0 && first_person
			visual, visual_err := arenaPres.NewVisual(store, renderer, actor, local_portal, s.scales)
			if visual_err == nil {

				if actor.Kind == session.KindKeen && actor.Owner == 0 {
					local_visual = visual
				}
				visuals = append(visuals, visual)

			} else {
				return fmt.Errorf("arena.RebuildElderPresentation: %w", visual_err)
			}

		}
		showcases := make([]*arenaPres.ShowcaseVisual, 0)
		for _, entity := range effective.Entities {

			if entity.Type != "showcase" {
				continue
			}
			props, props_err := levels.DecodeEntityProps[levels.ShowcaseProps](entity)
			if props_err == nil {

				kind, kind_ok := showcaseActorKind(props.Kind)
				if kind_ok == true {

					state := props.State
					if state == "" {
						state = levels.DefaultShowcaseState(props.Kind)
					}
					rotation := entity.Transform.Rotation.Quaternion()
					forward := rotation.Rotate(maths.V3(0, 0, -1))
					yaw := float32(math.Atan2(float64(forward.X), float64(-forward.Z)))
					showcase, show_err := arenaPres.NewShowcaseVisual(store, renderer, s.scales, arenaPres.ShowcaseSpec{
						Kind: kind, State: state, Position: entity.Transform.Position.Vector(),
						Yaw: yaw, Phase: props.Phase,
					})
					if show_err == nil {
						showcases = append(showcases, showcase)
					} else {
						return fmt.Errorf("arena.RebuildElderPresentation: Showcase %q: %w", entity.ID, show_err)
					}

				} else {
					return fmt.Errorf("arena.RebuildElderPresentation: Showcase %q has unknown kind %q", entity.ID, props.Kind)
				}

			} else {
				return fmt.Errorf("arena.RebuildElderPresentation: Showcase %q: %w", entity.ID, props_err)
			}

		}
		signs, err := addShowcaseSigns(renderer, store, effective)
		if err == nil {

			gun, err := arenaPres.NewViewmodelGun(renderer, store)
			if err == nil {

				gun.SetOverlay(true)
				tracers, err := arenaPres.NewTracers(renderer, store, 24)
				if err == nil {

					s.mechVisuals = mechanics
					s.visuals = visuals
					s.showcases = showcases
					s.showcaseSigns = signs
					s.localVisual = local_visual
					s.gunInst = gun
					s.tracers = tracers
					s.showcaseIDs = make(map[string]bool, len(effective.Entities))
					for _, entity := range effective.Entities {
						if entity.Type == "showcase" {
							s.showcaseIDs[entity.ID] = true
						}
					}
					s.elderSeen = make(map[string]bool)
					for _, handle := range s.elderRuntime.adapter.World().Owned() {
						s.elderSeen[handle] = true
					}
					return nil

				} else {
					return fmt.Errorf("arena.RebuildElderPresentation: %w", err)
				}

			} else {
				return fmt.Errorf("arena.RebuildElderPresentation: %w", err)
			}

		} else {
			return fmt.Errorf("arena.RebuildElderPresentation: %w", err)
		}

	} else {
		return fmt.Errorf("arena.RebuildElderPresentation: %w", err)
	}

}

// reconcileElderOverlay applies only the visual delta for newly committed
// overlay objects. Pickup and showcase additions never call UploadLevelScene or
// wait for the GPU device; only tile structure changes and removals fall back
// to the full presentation rebuild until chunked overlay rendering lands.
func (s *arenaLevelSession) reconcileElderOverlay() error {

	adapter := s.elderRuntime.adapter
	owned := adapter.World().Owned()
	current := make(map[string]bool, len(owned))
	for _, handle := range owned {
		current[handle] = true
	}
	added := make([]string, 0)
	for _, handle := range owned {
		if s.elderSeen[handle] == false {
			added = append(added, handle)
		}
	}
	removed := 0
	for handle := range s.elderSeen {
		if current[handle] == false {
			removed++
		}
	}
	effective := s.sim.LevelWorld().Level
	tile_ids := make(map[string]bool, len(effective.Tiles))
	for _, tile := range effective.Tiles {
		tile_ids[tile.ID] = true
	}
	entities := make(map[string]levels.EntitySpec, len(effective.Entities))
	for _, entity := range effective.Entities {
		entities[entity.ID] = entity
	}
	full_rebuild := removed > 0
	need_pickups := false
	var new_showcases []levels.EntitySpec
	for _, handle := range added {

		id := "hx_" + handle
		if tile_ids[id] == true {

			full_rebuild = true
			continue

		}
		entity, exists := entities[id]
		if exists == false {

			full_rebuild = true
			continue

		}
		switch entity.Type {

		case "pickup":
			need_pickups = true

		case "showcase":
			new_showcases = append(new_showcases, entity)

		default:
			full_rebuild = true

		}

	}
	if full_rebuild == true {
		if err := s.rebuildElderPresentation(); err != nil {
			return err
		}
	} else {

		if need_pickups == true {
			if err := s.mechVisuals.AddPickups(s.host.Renderer(), s.host.Store(), s.sim.Pickups()); err != nil {
				return fmt.Errorf("arena.ReconcileElderOverlay: %w", err)
			}
		}
		for _, entity := range new_showcases {

			if s.showcaseIDs[entity.ID] == true {
				continue
			}
			props, err := levels.DecodeEntityProps[levels.ShowcaseProps](entity)
			if err == nil {

				kind, ok := showcaseActorKind(props.Kind)
				if ok == true {

					state := props.State
					if state == "" {
						state = levels.DefaultShowcaseState(props.Kind)
					}
					rotation := entity.Transform.Rotation.Quaternion()
					forward := rotation.Rotate(maths.V3(0, 0, -1))
					yaw := float32(math.Atan2(float64(forward.X), float64(-forward.Z)))
					visual, err := arenaPres.NewShowcaseVisual(s.host.Store(), s.host.Renderer(), s.scales, arenaPres.ShowcaseSpec{
						Kind: kind, State: state, Position: entity.Transform.Position.Vector(), Yaw: yaw, Phase: props.Phase,
					})
					if err == nil {

						s.showcases = append(s.showcases, visual)
						s.showcaseIDs[entity.ID] = true

					} else {
						return fmt.Errorf("arena.ReconcileElderOverlay: Showcase %q: %w", entity.ID, err)
					}

				} else {
					return fmt.Errorf("arena.ReconcileElderOverlay: Showcase %q has unknown kind %q", entity.ID, props.Kind)
				}

			} else {
				return fmt.Errorf("arena.ReconcileElderOverlay: Showcase %q: %w", entity.ID, err)
			}

		}

	}
	s.elderSeen = current
	s.elderRevision = uint64(adapter.World().Revision())
	return nil

}

// configureElderShimmer installs the presentation fade-in on the live runtime.
// Brain writes and autonomous conjures remain staged for three seconds while
// the shimmer appears; only then does the harness commit the physical objects.
func (s *arenaLevelSession) configureElderShimmer() {

	if s == nil || s.elderRuntime == nil {
		return
	}
	callback := func(previews []elderagent.ShimmerPreview, duration float32) {
		s.beginElderShimmer(previews, duration)
	}
	if s.elderRuntime.agent != nil {

		s.elderRuntime.agent.SetCommitDelay(shimmerDuration)
		s.elderRuntime.agent.SetShimmerCallback(callback)

	}
	if s.elderRuntime.conjurer != nil {

		s.elderRuntime.conjurer.delay = shimmerDuration
		s.elderRuntime.conjurer.shimmer = callback

	}

}

func (s *arenaLevelSession) beginElderShimmer(previews []elderagent.ShimmerPreview, duration float32) {

	if duration <= 0 {
		return
	}
	now := s.sim.Time()
	for index, preview := range previews {

		size := preview.Size
		if size.LengthSquared() < 1e-8 {
			size = maths.V3(1, 1, 1)
		}
		s.elderShimmers = append(s.elderShimmers, elderShimmer{
			center: preview.Center, size: size, yaw: preview.Yaw,
			start: now, end: now + duration, phase: float32(index) * 0.77,
		})

	}

}

// updateElderShimmer drives portal-style shimmer volumes plus branching
// lightning around their box edges. The six shimmer faces preview the exact
// future object dimensions; no light-dot particles are spawned.
func (s *arenaLevelSession) updateElderShimmer(dt float32) {

	if s == nil || s.fxSys == nil {
		return
	}
	now := s.sim.Time()
	kept := s.elderShimmers[:0]
	for _, shimmer := range s.elderShimmers {
		if now < shimmer.end {
			kept = append(kept, shimmer)
		}
	}
	s.elderShimmers = kept
	if len(s.elderShimmers) == 0 {

		if s.host != nil && s.host.Renderer() != nil {
			s.host.Renderer().SetShimmerPreviewBoxes(nil)
		}
		return

	}
	boxes := make([]vulkan.ShimmerPreviewBox, 0, len(s.elderShimmers))
	for _, shimmer := range s.elderShimmers {

		progress := (now - shimmer.start) / (shimmer.end - shimmer.start)
		if progress < 0 {
			progress = 0
		}
		if progress > 1 {
			progress = 1
		}
		// True alpha fade-in over the complete preview: fully transparent at
		// progress 0 and fully visible at progress 1. Bounds stay exact so the
		// box always previews the future entity dimensions.
		fade := shimmerFadeAlpha(progress)
		boxes = append(boxes, vulkan.ShimmerPreviewBox{
			Center: shimmer.center, Size: shimmer.size, Yaw: shimmer.yaw,
			Tint: [4]float32{0.52, 0.82, 1.0, fade},
		})

	}
	if s.host != nil && s.host.Renderer() != nil {
		s.host.Renderer().SetShimmerPreviewBoxes(boxes)
	}
	s.elderShimmerAcc -= dt
	if s.elderShimmerAcc > 0 {
		return
	}
	s.elderShimmerAcc = 0.16
	for index, shimmer := range s.elderShimmers {

		progress := (now - shimmer.start) / (shimmer.end - shimmer.start)
		envelope := float32(math.Sin(math.Pi * float64(progress)))
		if envelope < 0.12 {
			envelope = 0.12
		}
		corners := shimmerBoxCorners(shimmer.center, shimmer.size)
		seed := uint64(now*1000) ^ uint64(index+1)*0x9e3779b97f4a7c15
		for edge := 0; edge < 4; edge++ {

			a := corners[(edge+int(now*9)+index)%len(corners)]
			b := corners[(edge*3+edge/2+1+index)%len(corners)]
			s.fxSys.LightningArc(a, b, seed+uint64(edge*131), 0.018+0.012*envelope, 0.15+0.12*envelope)

		}
		s.fxSys.AddLight(shimmer.center, [3]float32{0.32, 0.64, 1.0}, 4.0+2.5*envelope, 2.1, 0.16)

	}

}

// updateElderHandGlow adds the luminous kinetic-power feedback at the Elder's
// two flat palms while he holds the aim state during a creation shimmer.
func (s *arenaLevelSession) updateElderHandGlow(dt float32) {

	if s == nil || s.fxSys == nil || s.sim == nil {
		return
	}
	any_aiming := false
	for _, actor := range s.sim.Actors() {

		if actor == nil || actor.Alive == false || actor.Kind != session.KindVorticonElder || actor.ElderAimTimer <= 0 {
			continue
		}
		any_aiming = true
		break

	}
	if any_aiming == false {

		s.elderHandGlowAcc = 0
		return

	}
	s.elderHandGlowAcc -= dt
	if s.elderHandGlowAcc > 0 {
		return
	}
	s.elderHandGlowAcc = 0.11
	for _, actor := range s.sim.Actors() {

		if actor == nil || actor.Alive == false || actor.Kind != session.KindVorticonElder || actor.ElderAimTimer <= 0 {
			continue
		}
		forward := session.AimDirection(actor.Yaw, 0)
		right := forward.Cross(maths.V3(0, 1, 0))
		if right.LengthSquared() < 1e-6 {
			right = maths.V3(1, 0, 0)
		}
		right = right.Normalize()
		chest := actor.Position.Add(maths.V3(0, 1.16, 0))
		left := chest.Add(forward.Scale(0.61)).Add(right.Scale(-0.19))
		right_hand := chest.Add(forward.Scale(0.61)).Add(right.Scale(0.19))
		pulse := 0.78 + 0.22*float32(math.Sin(float64(s.sim.Time()*11.0)))
		color := [4]float32{0.62, 0.88, 1.0, 0.92}
		s.fxSys.SpawnGlow(left, color, 0.25*pulse, 0.2)
		s.fxSys.SpawnGlow(right_hand, color, 0.25*pulse, 0.2)
		s.fxSys.AddLight(chest.Add(forward.Scale(0.55)), [3]float32{0.34, 0.68, 1.0}, 5.0+2.0*pulse, 2.1, 0.14)
		if int(s.sim.Time()*17.0)%2 == 0 {

			seed := uint64(s.sim.Tick())*0x9e3779b97f4a7c15 ^ uint64(actor.ID)*0xbf58476d1ce4e5b9
			s.fxSys.LightningArc(left, right_hand, seed, 0.014, 0.13)
			s.fxSys.LightningArc(left, left.Add(forward.Scale(0.28)), seed+17, 0.011, 0.12)
			s.fxSys.LightningArc(right_hand, right_hand.Add(forward.Scale(0.28)), seed+29, 0.011, 0.12)

		}

	}

}
