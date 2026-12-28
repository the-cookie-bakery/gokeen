package arena

import engcamera "gokeen/engine/camera"
import "gokeen/engine/fx"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/platforms/sdl2"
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
import "errors"
import "fmt"
import "math"
import "time"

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
		if lerr == nil {
			level = lvl
		} else {
			return "", false, fmt.Errorf("arena.PlayClient: Load host level: %w", lerr)
		}

	} else {

		lvl, _, lerr := host.Library().Load(levelID)
		if lerr == nil {
			level = lvl
		} else {
			return "", false, fmt.Errorf("arena.PlayClient: Load level %q: %w", levelID, lerr)
		}

	}
	world, err := session.WorldFromLevel(host.Store(), level)
	if err == nil {
		if ships, err := presentation.UploadLevelScene(host.Renderer(), host.Store(), level); err == nil {

			mech_sim, err := session.NewFromLevel(level, world, session.Config{})
			if err == nil {

				mech_doors := mech_sim.Doors()
				mech_key_doors := mech_sim.KeyDoors()
				mech_pickups := mech_sim.Pickups()
				mech_visuals, err := arenaPres.SetupMechanics(host.Renderer(), host.Store(), mech_sim.Elevators(), mech_doors, mech_key_doors, mech_pickups)
				if err == nil {

					latest_elevators := mech_sim.Elevators()
					keys := make(map[int]bool)
					mouse := make(map[int]bool)
					host.Window().SetTitle("GoKeen Arena (LAN)")
					host.Window().ReleaseMouse()
					host.Window().CaptureMouse()
					gun_inst, err := arenaPres.NewViewmodelGun(host.Renderer(), host.Store())
					if err == nil {

						gun_inst.SetOverlay(true)
						tracers, err := arenaPres.NewTracers(host.Renderer(), host.Store(), 24)
						if err == nil {

							local_index := client.SessionIndex()
							scales := arenaPres.NewScales(host.Store())
							visuals := make(map[session.ActorID]*arenaPres.Visual)
							order := make([]session.ActorID, 0)
							actor_copies := make(map[session.ActorID]*session.Actor)
							local_copy := &session.Actor{}
							var localID session.ActorID
							initial_cam_mode := arenaPres.InitialCameraMode(level)
							var local_visual *arenaPres.Visual
							ensure_visual := func(id session.ActorID, a *session.Actor, value session.Actor) error {

								v, ok := visuals[id]
								if ok == false {

									local_portal := a.Kind == session.KindKeen && a.Owner == local_index && initial_cam_mode == engcamera.ModeFirstPerson
									created, err := arenaPres.NewVisual(host.Store(), host.Renderer(), a, local_portal, scales)
									if err == nil {

										visuals[id] = created
										v = created
										if a.Kind == session.KindKeen && a.Owner == local_index {
											local_visual = v
										}
										order = append(order, id)

									} else {
										return err
									}

								}
								*v.ActorRef() = value
								return nil

							}

							// Local movement prediction and reconciliation state.
							var predictor *session.Predictor
							var pending []pendingInput
							var last_snap_tick uint64
							var correction_offset maths.Vec3

							batch := ui.Batch{}
							hud := arenaPres.NewHUD(level)
							camera_rig := arenaPres.NewCamera(level, mech_sim.World, mech_sim, initial_cam_mode)
							cam_controller := camera_rig.Controller
							kind_lookup := func(id session.ActorID) session.ActorKind {

								if a, ok := actor_copies[id]; ok == false {
									return 0
								} else {
									return a.Kind
								}

							}
							actor_lookup := func(id session.ActorID) *session.Actor {

								if a, ok := actor_copies[id]; ok == false {
									return nil
								} else {
									return a
								}

							}
							audio_director := arenaPres.NewAudio(host.Audio())
							defer audio_director.StopArenaAmbience()
							audio_director.StartArenaAmbience()
							audio_director.UpdateAudioListener(level.Spawn.Position.Vector().Add(maths.V3(0, 1.49, 0)), session.AimDirection(hud.ViewYaw, 0))
							fx_sys := fx.NewSystem(0xC0FFEE)
							var hazards arenaPres.HazardEffects
							defer host.Renderer().SetHazardEffects(nil, [8][4]float32{})
							vm := viewmodel.NewState()
							var is_last_grounded bool
							var last_fall_speed float32
							var mote_timer float32
							paused := false
							pause_selection := 0
							const fixed_dt = float32(1.0 / 120.0)
							var human *session.Actor
							had_snapshot := false
							was_alive := false

							reconcile := func() {

								latest, ok := client.LatestSnapshot()
								if ok == false || latest.Tick == last_snap_tick {
									return
								}
								last_snap_tick = latest.Tick
								var auth *session.Actor
								for i := range latest.Actors {

									a := latest.Actors[i]
									if a.Kind == session.KindKeen && a.Owner == local_index {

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
									correction_offset = maths.Vec3{}
									was_alive = auth.Alive
									return

								}
								old_pos := predictor.Actor.Position.Add(correction_offset)
								prev_alive := predictor.Actor.Alive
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
								if auth.Alive == true {
									for _, p := range pending {
										predictor.Step(p.cmd, p.dt)
									}
								}
								new_pos := predictor.Actor.Position
								if auth.Alive && prev_alive && auth.Effect.Kind != session.EffectFrozen {

									off := old_pos.Sub(new_pos)
									if off.Length() > 1.0 {
										off = off.Normalize()
									}
									correction_offset = off

								} else {
									correction_offset = maths.Vec3{}
								}
								was_alive = auth.Alive

							}

							draw_and_present := func(is_overlay bool, dt float32) error {

								ui_mouse_x, ui_mouse_y := host.UIMouse()
								w, h := host.Renderer().Extent()
								if (w <= 0 || h <= 0) == false {

									if human != nil {
										camera_rig.UpdateTargets(human, hud.ViewYaw, hud.ViewPitch)
									}
									camera_state := cam_controller.Sample(dt)
									eye := camera_state.Eye
									aim := camera_state.Forward()
									up := camera_state.Up
									if human == nil {

										eye = level.Spawn.Position.Vector().Add(maths.V3(0, 1.49, 0))
										aim = session.AimDirection(hud.ViewYaw, 0)
										up = maths.V3(0, 1, 0)

									}
									vp := camera_state.ViewProjection(float32(w) / float32(h))
									host.Renderer().SetCamera(vp, eye)
									host.Renderer().SetClipPlanes(camera_state.Projection.Near, camera_state.Projection.Far)
									host.Renderer().SetScreenFX(arenaPres.ScreenFX(&hud, human, vp))
									audio_director.UpdateAudioListener(eye, aim)
									right := aim.Cross(up).Normalize()
									if right.LengthSquared() < 1e-6 {
										right = maths.V3(1, 0, 0)
									}
									cam_up := up
									if cam_up.LengthSquared() < 1e-6 {
										cam_up = maths.V3(0, 1, 0)
									}
									vision_visuals := make([]*arenaPres.Visual, 0, len(order))
									for _, id := range order {
										if v := visuals[id]; v != nil {
											vision_visuals = append(vision_visuals, v)
										}
									}
									arenaPres.UpdateRobotVision(fx_sys, mech_sim.World, vision_visuals, actor_lookup)
									arenaPres.UpdateAlerts(fx_sys, vision_visuals, nil)
									hazards.Update(host.Renderer(), fx_sys, level, vision_visuals, eye, dt)
									fx_sys.Build(eye, right, cam_up)
									fx_sys.BuildBlood(eye, right, cam_up)
									host.Renderer().SetFX(fx_sys.Additive, fx_sys.Alpha)
									host.Renderer().SetBlood(fx_sys.Blood)
									arenaPres.UpdateMechanics(host.Renderer(), latest_elevators, mech_doors, mech_key_doors, mech_pickups, eye, aim, cam_up, w, h, mech_visuals, fx_sys, dt)
									show_gun := local_visual != nil && human != nil && human.Alive && human.Effect.Kind != session.EffectFrozen && cam_controller.Mode() != engcamera.ModeThirdPerson
									if show_gun == true {
										if model, ok := local_visual.KeenGunModel(); ok == true {
											gun_inst.SetTransform(model)
										} else {
											show_gun = false
										}
									}
									if show_gun == false {
										gun_inst.SetTransform(maths.M4Scale(maths.Vec3{}))
									}

									batch.Reset(float32(w), float32(h))
									keen_score, alien_score := 0, 0
									winner := session.TeamNone
									if snap, ok := client.LatestSnapshot(); ok == true {

										keen_score, alien_score = snap.Score[session.TeamKeen], snap.Score[session.TeamAlien]
										winner = snap.Winner

									}
									gamehud.DrawArenaHUD(&batch, float32(w), float32(h), keen_score, alien_score, winner, human, hud)
									gamehud.DrawObjectives(&batch, float32(w), float32(h), mech_sim.Objectives())
									if had_snapshot == false {

										pw2 := float32(360)
										px, py := float32(w)*0.5-pw2*0.5, float32(h)*0.5-46
										gameui.DrawPanel(&batch, px, py, pw2, 92)
										batch.TextCentered(float32(w)*0.5, py+20, 3, "CONNECTED", ui.ColorGreen)
										batch.TextCentered(float32(w)*0.5, py+58, 2, "WAITING FOR FIRST SNAPSHOT", ui.ColorDim)

									}
									if is_overlay == true {
										gamehud.DrawPauseOverlay(&batch, float32(w), float32(h), pause_selection, ui_mouse_x, ui_mouse_y, "LAN CLIENT - INPUT PAUSED, HOST CONTINUES")
									}
									host.Renderer().SetUI(batch.Vertices)
									return nil

								} else {
									return nil
								}

							}

							refresh_snapshot := func(dt float32) error {

								fx_sys.Update(dt)
								ships.Update(fx_sys, dt)
								fx_sys.UpdateBlood(dt, world)
								arenaPres.ApplyFXLights(host.Renderer(), fx_sys)
								// Decay visual prediction correction and message timers.
								if dt > 0 {

									if correction_offset.LengthSquared() > 1e-6 {

										decay := float32(math.Exp(-float64(dt) / 0.09))
										correction_offset = correction_offset.Scale(decay)
										if correction_offset.LengthSquared() < 1e-5 {
											correction_offset = maths.Vec3{}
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

								snap, ok := client.InterpolatedSnapshot(50*time.Millisecond, local_index)
								latest, latest_ok := client.LatestSnapshot()
								if (ok == false && latest_ok == false) == false {

									had_snapshot = true
									if ok == false {
										snap = latest
									}
									if latest_ok == true {

										latest_elevators = latest.Elevators
										mech_sim.ApplyScriptState(latest)
										mech_sim.ApplyKeycardState(latest.KeyDoors, latest.Pickups)
										mech_key_doors = mech_sim.KeyDoors()
										mech_pickups = mech_sim.Pickups()

									}
									for i := range snap.Actors {

										a := snap.Actors[i]
										is_local := a.Kind == session.KindKeen && a.Owner == local_index
										if is_local == true {

											ptr := local_copy
											actor_copies[a.ID] = ptr
											if err := ensure_visual(a.ID, ptr, a); err == nil {

												localID = a.ID
												human = ptr
												continue

											} else {
												return err
											}

										}
										ptr, exists := actor_copies[a.ID]
										if exists == false {

											copy_val := a
											ptr = &copy_val
											actor_copies[a.ID] = ptr

										}
										if err := ensure_visual(a.ID, ptr, a); err != nil {
											return err
										}

									}
									// Override the local actor copy with predicted movement while keeping
									// authoritative health/ammo/reload fields from the newest snapshot.
									if predictor != nil {
										if _, exists := actor_copies[localID]; exists == true {

											applyPredictedLocal(local_copy, predictor, correction_offset, latest, local_index)
											actor_copies[localID] = local_copy
											human = local_copy

										}
									}
									if human != nil && human.Alive && was_alive == false {

										hud.ViewYaw = 0
										hud.ViewPitch = 0

									}
									was_alive = human != nil && human.Alive

									arenaPres.DecayHUD(&hud, dt, human)
									if human != nil && human.Alive {

										if human.Grounded && is_last_grounded == false && last_fall_speed < -3.5 {

											strength := clamp01f((-last_fall_speed - 3.5) / 9.0)
											fx_sys.LandingDust(human.Position, [4]float32{}, strength)
											vm.OnLand(strength)

										}
										is_last_grounded = human.Grounded
										last_fall_speed = human.Velocity.Y

									} else {

										is_last_grounded = false
										last_fall_speed = 0

									}
									mote_timer -= dt
									if mote_timer <= 0 && human != nil {

										mote_timer = 0.16
										fx_sys.SpawnMote(human.Position.Add(maths.V3(0, 1.4, 0)), 4.2, [4]float32{0.62, 0.74, 0.9, 0.16})

									}
									fx_sys.ClearBlobShadows()
									for _, id := range order {

										v := visuals[id]
										arenaPres.UpdateVisual(v, scales, level, dt, actor_lookup)
										if v.TakeExplosion() == true {
											arenaPres.SpawnAlienExplosion(fx_sys, world, v.ActorRef(), host.Settings().Gore)
										}
										if v.IsPortalOnly() == false {
											arenaPres.AddActorBlobShadow(host.Renderer(), fx_sys, world, v.ActorRef())
										}

									}

									// Replicated gameplay events drive tracers, hit markers, and alerts.
									events := client.TakeEvents()
									var humanID session.ActorID
									if human != nil {

										humanID = human.ID
										audio_director.UpdateAudioListener(human.Eye(), session.AimDirection(hud.ViewYaw, hud.ViewPitch))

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
									audio_director.HandleEvents(events, humanID, local_index, kind_lookup)
									muzzles := arenaPres.MuzzleResolver{
										VisualOf: func(id session.ActorID) *arenaPres.Visual {
											return visuals[id]
										},
									}
									arenaPres.HandleFX(fx_sys, world, events, humanID, kind_lookup, muzzles, host.Settings().Gore)
									arenaPres.DrawTracers(tracers)
									return nil

								} else {
									return nil
								}

							}

							leave_to_menu := func() (string, bool, error) {

								client.SendInput(session.Command{})
								host.Window().ReleaseMouse()
								host.Window().SetCursorVisible(true)
								if host.MenuMode() == false {
									return "", true, nil
								} else {
									return MenuSentinel, false, nil
								}

							}

							result_next := ""
							result_quit := false
							var loop *runtime.Runtime

							finish_frame := func() {
								if host.AdvanceFrame() == true {

									result_next = ""
									result_quit = true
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
									result_quit = true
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
									next, quit, err := leave_to_menu()
									result_next, result_quit = next, quit
									return true, err
								default:

								}
								if paused == true {

									in, err := host.PollUIInput()
									if err == nil {

										if in.Quit == true {

											host.Window().ReleaseMouse()
											result_quit = true
											return true, nil

										}
										pw, ph := float32(in.Width), float32(in.Height)
										for i := 0; i < 2; i++ {
											if pauseButtonRect(pw, ph, i).Contains(in.MouseX, in.MouseY) == true {
												pause_selection = i
											}
										}
										if in.Pressed(gameui.KeyUp) || in.Pressed(gameui.KeyDown) {
											pause_selection = 1 - pause_selection
										}
										activate := in.Pressed(gameui.KeyEnter)
										for i := 0; i < 2; i++ {
											if in.Clicked && pauseButtonRect(pw, ph, i).Contains(in.ClickX, in.ClickY) {

												pause_selection = i
												activate = true

											}
										}
										if in.Pressed(gameui.KeyEscape) || (activate && pause_selection == 0) {

											paused = false
											host.Window().CaptureMouse()
											keys = make(map[int]bool)
											mouse = make(map[int]bool)
											return false, nil

										}
										if activate && pause_selection == 1 {

											next, quit, err := leave_to_menu()
											result_next, result_quit = next, quit
											return true, err

										}
										return false, nil

									} else {
										return false, err
									}

								}
								for {

									event, ok := host.Window().Poll()
									if ok == false {
										break
									}
									switch event.Type {

									case sdl2.EventQuit:
										host.Window().ReleaseMouse()
										host.Window().SetCursorVisible(true)
										result_quit = true
										return true, nil

									case sdl2.EventKey:
										keys[event.Key] = event.Action != 0
										if event.Action == 1 && event.Key == int('v') {
											if cam_controller.Toggle(0.35) == true {

												portal_only := cam_controller.Mode() != engcamera.ModeThirdPerson
												if local_visual != nil {
													local_visual.SetPortalOnly(portal_only)
												}

											}
										}
										if event.Action == 1 && event.Key == gameui.KeyEscape {

											paused = true
											pause_selection = 0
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
								if paused == false {

									cmd := session.Command{
										Yaw: hud.ViewYaw, Pitch: hud.ViewPitch,
										Jump: keys[int(' ')], Fire: keys[int('f')] || mouse[1], Reload: keys[int('r')],
										Special: keys[1073742048] || keys[1073742052],
										Dodge:   keys[1073742050] || keys[1073742054],
									}
									if human != nil {

										camera_rig.UpdateTargets(human, hud.ViewYaw, hud.ViewPitch)
										cam_state := cam_controller.Sample(0)
										aim_dir := cam_state.Target.Sub(cam_state.Eye)
										if aim_dir.LengthSquared() > 1e-8 {

											cmd.HasAimRay = true
											cmd.AimOrigin = cam_state.Eye
											cmd.AimDirection = aim_dir.Normalize()

										}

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
									local_visual.NoteKeenInput(cmd)
									if predictor != nil && predictor.Actor.Alive {

										seq := client.SendInput(cmd)
										if seq != 0 {

											predictor.Step(cmd, fixed_dt)
											pending = append(pending, pendingInput{seq: seq, cmd: cmd, dt: fixed_dt})
											if len(pending) > 240 {
												pending = append([]pendingInput(nil), pending[len(pending)-240:]...)
											}

										}

									} else {
										client.SendInput(session.Command{})
									}
									return nil

								} else {
									return nil
								}

							}

							render := func(alpha float32, frame_dt float32) error {

								_ = alpha
								dt := frame_dt
								if dt > 0.1 {
									dt = 0.1
								}
								if err := refresh_snapshot(dt); err == nil {
									if err := draw_and_present(paused, dt); err == nil {

										finish_frame()
										return nil

									} else {
										return err
									}
								} else {
									return err
								}

							}

							present := func() error {

								if err := host.Renderer().Frame(); err != nil {

									if errors.Is(err, vulkan.ErrOutOfDate) == true {

										iw, ih := host.Window().Size()
										return host.Renderer().Resize(iw, ih)

									} else {
										return err
									}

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
							if err := loop.Run(); err == nil {
								return result_next, result_quit, nil
							} else {
								return "", false, err
							}

						} else {
							return "", false, fmt.Errorf("arena.PlayClient: Add tracer visual: %w", err)
						}

					} else {
						return "", false, fmt.Errorf("arena.PlayClient: Add viewmodel: %w", err)
					}

				} else {
					return "", false, err
				}

			} else {
				return "", false, fmt.Errorf("arena.PlayClient: Build client mechanics: %w", err)
			}

		} else {
			return "", false, fmt.Errorf("arena.PlayClient: Upload scene: %w", err)
		}
	} else {
		return "", false, fmt.Errorf("arena.PlayClient: Build client collision world: %w", err)
	}

}
