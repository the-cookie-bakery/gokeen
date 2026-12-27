package arena

import (
	"encoding/json"
	"fmt"

	"gokeen/game/editor"
	arenaPres "gokeen/game/presentation/arena"
	"gokeen/game/session"
	"gokeen/game/world"
	"gokeen/levels"
)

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
	if host == nil {
		return nil, fmt.Errorf("PLAYTEST: nil host")
	}
	host.SetInPlaytest(true)
	scene, err := newLevelSession(host, level, []session.PlayerConfig{{Name: "Playtest", Team: session.TeamKeen}}, nil, "")
	if err != nil {
		host.SetInPlaytest(false)
		return nil, err
	}
	scene.external_driver = true
	scene.loop = nil
	return &Playtest{host: host, scene: scene}, nil
}

// Step advances the playtest simulation by one fixed tick.
func (p *Playtest) Step(dt float32) error {
	if p.scene == nil || p.stopped {
		return nil
	}
	var savedKeys map[int]bool
	var savedMouse map[int]bool
	if p.editing {
		savedKeys = p.scene.keys
		savedMouse = p.scene.mouse
		p.scene.keys = make(map[int]bool)
		p.scene.mouse = make(map[int]bool)
		defer func() {
			p.scene.keys = savedKeys
			p.scene.mouse = savedMouse
		}()
	}
	if err := p.scene.Step(dt); err != nil {
		return err
	}
	if p.scene.quit || p.scene.next != "" {
		p.stopped = true
		if p.scene.next != "" && p.scene.next != MenuSentinel {
			p.message = "PLAYTEST REACHED DOOR -> " + p.scene.next
		} else {
			p.message = "PLAYTEST ENDED"
		}
	}
	return nil
}

// Render draws the playtest frame.
func (p *Playtest) Render(alpha float32, frame_dt float32) error {
	if p.scene == nil {
		return nil
	}
	return p.scene.Render(alpha, frame_dt)
}

// Poll processes SDL events for the active playtest view.
func (p *Playtest) Poll() (editor.PlaytestEvent, error) {
	if p.scene == nil {
		return editor.PlaytestEvent{Stop: true}, nil
	}
	if p.stopped {
		return editor.PlaytestEvent{Stop: true, Message: p.message}, nil
	}
	driver := &arenaDriver{session: p.scene}
	stop, err := driver.Poll()
	if err != nil {
		return editor.PlaytestEvent{}, err
	}
	if p.scene.toggle_requested {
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
	if stop {
		return editor.PlaytestEvent{Stop: true, Message: "PLAYTEST ENDED"}, nil
	}
	return editor.PlaytestEvent{}, nil
}

// ApplyLevel hot-patches the running playtest.
func (p *Playtest) ApplyLevel(next *levels.Level) error {
	if p.scene == nil || next == nil {
		return nil
	}
	if levelRenderSceneChanged(p.scene.level, next) {
		return p.rebuildForLevel(next)
	}
	if _, err := p.scene.sim.PatchLevel(p.host.Store(), p.host.Library().Resolver, p.host.Library().Registry, next); err != nil {
		return err
	}
	p.scene.level = next
	mechanics, err := arenaPres.SetupMechanics(p.host.Renderer(), p.scene.sim.Elevators(), p.scene.sim.Doors())
	if err != nil {
		return err
	}
	p.scene.mechVisuals = mechanics
	return nil
}

func (p *Playtest) rebuildForLevel(next *levels.Level) error {
	if _, err := sessionPlanPatch(p.host, p.scene.level, next); err != nil {
		return err
	}
	oldScene := p.scene
	oldSnapshot := oldScene.sim.Snapshot()
	players := append([]session.PlayerConfig(nil), oldScene.sim.Config.Players...)
	_ = oldScene.Exit()
	newScene, err := newLevelSession(p.host, next, players, nil, "")
	if err != nil {
		return err
	}
	newScene.external_driver = true
	newScene.loop = nil
	newScene.sim.ApplyActorState(oldSnapshot.Actors)
	newScene.sim.ApplyScriptState(oldSnapshot)
	newScene.hud.ViewYaw = oldScene.hud.ViewYaw
	newScene.hud.ViewPitch = oldScene.hud.ViewPitch
	p.scene = newScene
	p.stopped = false
	p.message = ""
	return nil
}

// SetEditing disables gameplay input while the editor view is active.
func (p *Playtest) SetEditing(editing bool) {
	p.editing = editing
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

// levelRenderSceneChanged reports whether changes require rebuilding the
// uploaded static render scene rather than patching gameplay only.
func levelRenderSceneChanged(current *levels.Level, next *levels.Level) bool {
	if current == nil || next == nil {
		return true
	}
	type renderKey struct {
		Style       string
		Environment levels.Environment
		Geometry    []levels.GeometryInstance
		Tiles       []levels.TileSpec
		Lights      []levels.LightSpec
	}
	currentData, _ := json.Marshal(renderKey{
		Style: current.Style, Environment: current.Environment,
		Geometry: current.Geometry, Tiles: current.Tiles, Lights: current.Lights,
	})
	nextData, _ := json.Marshal(renderKey{
		Style: next.Style, Environment: next.Environment,
		Geometry: next.Geometry, Tiles: next.Tiles, Lights: next.Lights,
	})
	return string(currentData) != string(nextData)
}

func sessionPlanPatch(host Host, current *levels.Level, next *levels.Level) (any, error) {
	if next == nil {
		return nil, fmt.Errorf("PLAYTEST: nil level")
	}
	plan, err := world.PlanPatch(host.Store(), current, next, host.Library().Resolver, host.Library().Registry)
	if err != nil {
		return nil, err
	}
	return plan, nil
}
