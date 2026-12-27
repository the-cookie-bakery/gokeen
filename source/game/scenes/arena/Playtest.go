package arena

import "gokeen/game/editor"
import arenaPres "gokeen/game/presentation/arena"
import "gokeen/game/session"
import "gokeen/levels"
import "fmt"

// Playtest adapts a reusable arena level scene to the editor's
// PlaytestSession interface without blocking the editor loop.
type Playtest struct {
	host    Host
	scene   *arenaLevelSession
	stopped bool
	message string
	editing bool
}

// NewPlaytest creates a live playtest session for level.
func NewPlaytest(host Host, level *levels.Level) (*Playtest, error) {

	if host != nil {

		host.SetInPlaytest(true)
		scene, err := newLevelSession(host, level, []session.PlayerConfig{{Name: "Playtest", Team: session.TeamKeen}}, nil, "")
		if err != nil {

			host.SetInPlaytest(false)
			return nil, err

		}
		scene.external_driver = true
		scene.loop = nil
		return &Playtest{host: host, scene: scene}, nil

	} else {
		return nil, fmt.Errorf("arena.NewPlaytest: PLAYTEST: nil host")
	}

}

// Step advances the playtest simulation by one fixed tick.
func (p *Playtest) Step(dt float32) error {

	if (p.scene == nil || p.stopped) == false {

		var saved_keys map[int]bool
		var saved_mouse map[int]bool
		if p.editing == true {

			saved_keys = p.scene.keys
			saved_mouse = p.scene.mouse
			p.scene.keys = make(map[int]bool)
			p.scene.mouse = make(map[int]bool)
			defer func() {

				p.scene.keys = saved_keys
				p.scene.mouse = saved_mouse

			}()

		}
		if err := p.scene.Step(dt); err == nil {

			if p.scene.quit || p.scene.next != "" {

				p.stopped = true
				if p.scene.next != "" && p.scene.next != MenuSentinel {
					p.message = "PLAYTEST REACHED DOOR -> " + p.scene.next
				} else {
					p.message = "PLAYTEST ENDED"
				}

			}
			return nil

		} else {
			return err
		}

	} else {
		return nil
	}

}

// Render draws the playtest frame.
func (p *Playtest) Render(alpha float32, frame_dt float32) error {

	if p.scene != nil {
		return p.scene.Render(alpha, frame_dt)
	} else {
		return nil
	}

}

// Poll processes SDL events for the active playtest view.
func (p *Playtest) Poll() (editor.PlaytestEvent, error) {

	if p.scene == nil {
		return editor.PlaytestEvent{Stop: true}, nil
	} else if p.stopped == true {
		return editor.PlaytestEvent{Stop: true, Message: p.message}, nil
	} else {

		driver := &arenaDriver{session: p.scene}
		stop, err := driver.Poll()
		if err == nil {

			if p.scene.toggle_requested == true {

				p.scene.toggle_requested = false
				return editor.PlaytestEvent{ToggleEdit: true}, nil

			}
			if p.scene.quit || p.scene.next != "" {

				p.stopped = true
				if p.scene.next != "" && p.scene.next != MenuSentinel {
					p.message = "PLAYTEST REACHED DOOR -> " + p.scene.next
				} else {
					p.message = "PLAYTEST ENDED"
				}
				return editor.PlaytestEvent{Stop: true, Message: p.message}, nil

			}
			if stop == false {
				return editor.PlaytestEvent{}, nil
			} else {
				return editor.PlaytestEvent{Stop: true, Message: "PLAYTEST ENDED"}, nil
			}

		} else {
			return editor.PlaytestEvent{}, err
		}

	}

}

// ApplyLevel hot-patches the running playtest.
func (p *Playtest) ApplyLevel(next *levels.Level) error {

	if p.scene == nil || next == nil {
		return nil
	} else {
		if levelRenderSceneChanged(p.scene.level, next) == true {
			return p.rebuildForLevel(next)
		} else {
			if _, err := p.scene.sim.PatchLevel(p.host.Store(), p.host.Library().Resolver, p.host.Library().Registry, next); err == nil {

				p.scene.level = next
				mechanics, err := arenaPres.SetupMechanics(p.host.Renderer(), p.host.Store(), p.scene.sim.Elevators(), p.scene.sim.Doors(), p.scene.sim.KeyDoors(), p.scene.sim.Pickups())
				if err == nil {

					p.scene.mechVisuals = mechanics
					return nil

				} else {
					return err
				}

			} else {
				return err
			}
		}
	}

}

func (p *Playtest) rebuildForLevel(next *levels.Level) error {

	if _, err := sessionPlanPatch(p.host, p.scene.level, next); err == nil {

		old_scene := p.scene
		old_snapshot := old_scene.sim.Snapshot()
		players := append([]session.PlayerConfig(nil), old_scene.sim.Config.Players...)
		_ = old_scene.Exit()
		new_scene, err := newLevelSession(p.host, next, players, nil, "")
		if err == nil {

			new_scene.external_driver = true
			new_scene.loop = nil
			new_scene.sim.ApplyActorState(old_snapshot.Actors)
			new_scene.sim.ApplyScriptState(old_snapshot)
			new_scene.hud.ViewYaw = old_scene.hud.ViewYaw
			new_scene.hud.ViewPitch = old_scene.hud.ViewPitch
			p.scene = new_scene
			p.stopped = false
			p.message = ""
			return nil

		} else {
			return err
		}

	} else {
		return err
	}

}

// SetEditing disables gameplay input while the editor view is active.
func (p *Playtest) SetEditing(is_editing bool) {
	p.editing = is_editing
}

// Close releases the playtest scene and ambience.
func (p *Playtest) Close() error {

	if p.scene != nil {

		_ = p.scene.Exit()
		p.scene = nil

	}
	p.host.SetInPlaytest(false)
	return nil

}
