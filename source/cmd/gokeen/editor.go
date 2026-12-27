package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"gokeen/engine/core"
	maths "gokeen/engine/mathematics"
	"gokeen/engine/platforms/sdl2"
	"gokeen/engine/renderers/vulkan"
	"gokeen/engine/ui"
	"gokeen/gameplay/session"
	"gokeen/levels"
)

type editorModal int

const (
	editorModalNone editorModal = iota
	editorModalProperties
	editorModalPause
)

type edFieldKind int

const (
	edFieldText edFieldKind = iota
	edFieldInt
	edFieldFloat
	edFieldOptionalFloat
	edFieldBool
)

type editorField struct {
	Key   string
	Label string
	Value string
	Kind  edFieldKind
}

type editorState struct {
	lib      *levels.Library
	level    *levels.Level
	dirty    bool
	status   string
	showHelp bool

	selected      int
	selectedTile  int
	palette       int
	paletteScroll int
	placeDist     float32
	cam           camera
	sceneDirty    bool

	undo [][]byte
	redo [][]byte

	modal        editorModal
	pauseSel     int
	fields       []editorField
	fieldActive  int
	propError    string
	propertyTile bool
}

type editorKeyAction int

const (
	editorKeyNone editorKeyAction = iota
	editorKeyPlaytest
	editorKeyPause
)

func (g *gameRuntime) editLevel(id levels.LevelID) (next string, quit bool, err error) {
	level, _, err := g.library.Load(id)
	if err != nil {
		return "", false, err
	}
	if err := g.renderer.UploadScene(g.store, level); err != nil {
		return "", false, fmt.Errorf("upload scene: %w", err)
	}
	yaw, pitch := float32(0), float32(-0.15)
	if level.Rules != nil {
		yaw = level.Spawn.Rotation[1] * maths.DegToRad
		pitch = level.Spawn.Rotation[0] * maths.DegToRad
		if pitch == 0 {
			pitch = -0.15
		}
	}
	ed := &editorState{
		lib:          g.library,
		level:        level,
		selected:     -1,
		selectedTile: -1,
		placeDist:    8,
		cam: camera{
			position: level.Spawn.Position.Vector().Add(maths.V3(0, 2.5, 0)),
			yaw:      yaw,
			pitch:    pitch,
			speed:    12,
		},
		showHelp: true,
		status:   fmt.Sprintf("EDITING %s", level.ID),
	}
	g.keys = make(map[int]bool)
	g.mouse = make(map[int]bool)
	g.window.CaptureMouse()
	g.window.SetCursorVisible(false)
	batch := ui.Batch{}
	wall := core.NewWallClock()
	palette := editorPalette(g.store.Pack(), level.Style)

	releaseToMenu := func() {
		g.window.ReleaseMouse()
		g.window.SetCursorVisible(true)
	}
	openModal := func(modal editorModal) {
		ed.modal = modal
		ed.propError = ""
		if modal == editorModalProperties {
			ed.pauseSel = 0
		}
		g.window.ReleaseMouse()
		g.window.SetCursorVisible(true)
		if w, h := g.renderer.Extent(); w > 0 && h > 0 {
			g.uiMouseX = float32(w) * 0.5
			g.uiMouseY = float32(h) * 0.5
		}
	}
	closeModal := func() {
		ed.modal = editorModalNone
		ed.propError = ""
		g.window.CaptureMouse()
		g.window.SetCursorVisible(false)
		g.keys = make(map[int]bool)
		g.mouse = make(map[int]bool)
		wall = core.NewWallClock()
	}

	for {
		start := time.Now()
		select {
		case <-g.signals:
			releaseToMenu()
			return "", true, nil
		default:
		}
		if ed.modal != editorModalNone {
			in, perr := g.pollUIInput()
			if perr != nil {
				return "", false, perr
			}
			if in.Quit {
				releaseToMenu()
				return "", true, nil
			}
			w, h := float32(in.Width), float32(in.Height)
			switch ed.modal {
			case editorModalPause:
				if in.pressed(keyEscape) {
					closeModal()
					break
				}
				if in.pressed(keyUp) {
					ed.pauseSel = (ed.pauseSel + 2) % 3
				}
				if in.pressed(keyDown) {
					ed.pauseSel = (ed.pauseSel + 1) % 3
				}
				activate := in.pressed(keyEnter)
				for i := 0; i < 3; i++ {
					r := editorPauseButtonRect(w, h, i)
					if in.Clicked && r.contains(in.ClickX, in.ClickY) {
						ed.pauseSel = i
						activate = true
					}
				}
				if activate {
					switch ed.pauseSel {
					case 0:
						closeModal()
					case 1:
						ed.save()
						if ed.dirty == false {
							closeModal()
						}
					case 2:
						releaseToMenu()
						return "", false, nil
					}
				}
			case editorModalProperties:
				close, apply := ed.handlePropertiesUI(in, w, h)
				if apply {
					if aerr := ed.applyProperties(); aerr != nil {
						ed.propError = aerr.Error()
					} else {
						close = true
					}
				}
				if close {
					closeModal()
				}
			}
		} else {
			action := editorKeyNone
			for {
				event, ok := g.window.Poll()
				if !ok {
					break
				}
				switch event.Type {
				case sdl2.EventQuit:
					releaseToMenu()
					return "", true, nil
				case sdl2.EventKey:
					g.keys[event.Key] = event.Action != 0
					if event.Action == 1 {
						act := ed.handleKey(event.Key, g.keys, palette, openModal)
						if act != editorKeyNone {
							action = act
						}
					}
				case sdl2.EventMouseButton:
					g.mouse[event.Button] = event.Action != 0
					if event.Action == 1 && event.Button == 1 {
						// Left click in fly mode places the current palette item.
						if ed.palette >= 0 && ed.palette < len(palette) {
							ed.placeFromPalette(palette[ed.palette])
						}
					}
				case sdl2.EventMouseMove:
					ed.cam.yaw += float32(event.MouseDX) * 0.0022 * g.settings.MouseSensitivity
					ed.cam.pitch -= float32(event.MouseDY) * 0.0022 * g.settings.MouseSensitivity
					ed.cam.pitch = clamp(ed.cam.pitch, -1.5, 1.5)
				case sdl2.EventMouseWheel:
					shift := g.keys[1073742049] || g.keys[1073742053]
					if shift {
						// Shift+wheel cycles the placeable entity type in the
						// sorted palette; wheel alone keeps changing place distance.
						steps := int(event.MouseDY)
						if steps == 0 {
							break
						}
						dir := 1
						if steps > 0 {
							dir = -1
						}
						for i := 0; i < absInt(steps); i++ {
							ed.cyclePalette(dir, palette)
						}
					} else {
						ed.placeDist += float32(event.MouseDY)
						ed.placeDist = clamp(ed.placeDist, 1, 128)
					}
				case sdl2.EventResize:
					if event.Width > 0 && event.Height > 0 {
						if rerr := g.renderer.Resize(event.Width, event.Height); rerr != nil {
							return "", false, rerr
						}
					}
				}
			}
			if action == editorKeyPause {
				openModal(editorModalPause)
			} else if action == editorKeyPlaytest {
				g.inPlaytest = true
				nextID, _, perr := g.playArenaLevel(ed.level, []session.PlayerConfig{{Name: "Playtest", Team: session.TeamKeen}}, nil, "")
				g.inPlaytest = false
				if perr != nil {
					ed.status = "PLAYTEST ERROR: " + perr.Error()
				} else if nextID != "" && nextID != menuSentinel {
					ed.status = "PLAYTEST REACHED DOOR -> " + nextID
				} else {
					ed.status = "PLAYTEST ENDED"
				}
				g.window.CaptureMouse()
				g.window.SetCursorVisible(false)
				g.keys = make(map[int]bool)
				g.mouse = make(map[int]bool)
				wall = core.NewWallClock()
			}
		}

		if ed.sceneDirty {
			if uerr := g.renderer.UploadScene(g.store, ed.level); uerr != nil {
				return "", false, uerr
			}
			ed.sceneDirty = false
		}
		frameSeconds := wall.Delta()
		dt := float32(frameSeconds)
		if dt > 0.1 {
			dt = 0.1
		}
		if ed.modal == editorModalNone {
			ed.cam.update(dt, g.keys)
		}
		w, h := g.renderer.Extent()
		if w <= 0 || h <= 0 {
			continue
		}
		aspect := float32(w) / float32(h)
		view := maths.LookAtRH(ed.cam.position, ed.cam.position.Add(ed.cam.forward()), maths.V3(0, 1, 0))
		proj := maths.PerspectiveRH(75*maths.DegToRad, aspect, 0.05, 400)
		vp := proj.Mul(view)
		g.renderer.SetCamera(vp, ed.cam.position)
		g.renderer.SetClipPlanes(0.05, 400)
		g.renderer.SetScreenFX(vulkan.ScreenFX{})
		g.renderer.SetFX(nil, nil)
		g.renderer.SetBlood(nil)

		batch.Reset(float32(w), float32(h))
		ed.drawOverlay(&batch, float32(w), float32(h), vp, palette)
		switch ed.modal {
		case editorModalProperties:
			ed.drawPropertiesModal(&batch, float32(w), float32(h), g.uiMouseX, g.uiMouseY)
		case editorModalPause:
			ed.drawPauseModal(&batch, float32(w), float32(h), g.uiMouseX, g.uiMouseY)
		}
		g.renderer.SetUI(batch.Vertices)
		if ferr := g.renderer.Frame(); ferr != nil {
			if !errors.Is(ferr, vulkan.ErrOutOfDate) {
				return "", false, ferr
			}
			iw, ih := g.window.Size()
			if rerr := g.renderer.Resize(iw, ih); rerr != nil {
				return "", false, rerr
			}
		}
		g.frameCount++
		if g.cfg.frames > 0 && g.frameCount >= g.cfg.frames {
			releaseToMenu()
			return "", true, nil
		}
		if elapsed := time.Since(start); elapsed < 4*time.Millisecond {
			time.Sleep(4*time.Millisecond - elapsed)
		}
	}
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func (ed *editorState) handleKey(key int, keys map[int]bool, palette []editorPaletteEntry, openModal func(editorModal)) editorKeyAction {
	ctrl := keys[1073742048] || keys[1073742052]
	shift := keys[1073742049] || keys[1073742053]
	if key >= int('1') && key <= int('9') {
		idx := key - int('1')
		if idx < len(palette) {
			ed.palette = idx
			ed.status = "PALETTE [" + strconv.Itoa(idx+1) + "] " + palette[idx].Info.Display
		}
		return editorKeyNone
	}
	switch key {
	case 'f', keyEnter:
		if ed.palette >= 0 && ed.palette < len(palette) {
			ed.placeFromPalette(palette[ed.palette])
		}
	case keyTab, ']':
		ed.cycleSelection(1)
	case '[':
		ed.cycleSelection(-1)
	case keyBackspace, 127:
		ed.deleteSelected()
	case 'r':
		if (ed.selected >= 0 && ed.selected < len(ed.level.Entities)) || (ed.selectedTile >= 0 && ed.selectedTile < len(ed.level.Tiles)) {
			if err := ed.openProperties(); err != nil {
				ed.status = "PROPERTIES ERROR: " + err.Error()
			} else {
				openModal(editorModalProperties)
			}
		} else {
			ed.status = "NOTHING SELECTED"
		}
	case 'c':
		ed.cloneSelected()
	case 'h':
		ed.showHelp = !ed.showHelp
	case 'p':
		return editorKeyPlaytest
	case keyEscape:
		return editorKeyPause
	case 's':
		if ctrl {
			ed.save()
		}
	case 'z':
		if ctrl {
			if shift {
				ed.redoAction()
			} else {
				ed.undoAction()
			}
		}
	case 'y':
		if ctrl {
			ed.redoAction()
		}
	}
	return editorKeyNone
}

func (ed *editorState) save() {
	if err := ed.lib.Save(ed.level); err != nil {
		ed.status = "SAVE FAILED: " + err.Error()
		return
	}
	ed.dirty = false
	ed.status = "SAVED " + ed.lib.Path(ed.level.ID)
}

func (ed *editorState) snapshot() ([]byte, error) {
	return levels.Marshal(ed.level)
}

func (ed *editorState) pushUndo() {
	data, err := ed.snapshot()
	if err != nil {
		return
	}
	ed.undo = append(ed.undo, data)
	if len(ed.undo) > 64 {
		ed.undo = append([][]byte(nil), ed.undo[len(ed.undo)-64:]...)
	}
	ed.redo = nil
}

func (ed *editorState) restoreSnapshot(data []byte) error {
	lvl, err := ed.lib.LoadBytes(data)
	if err != nil {
		return err
	}
	ed.level = lvl
	if ed.selected >= len(lvl.Entities) {
		ed.selected = len(lvl.Entities) - 1
	}
	if ed.selectedTile >= len(lvl.Tiles) {
		ed.selectedTile = len(lvl.Tiles) - 1
	}
	ed.dirty = true
	ed.sceneDirty = true
	return nil
}

func (ed *editorState) undoAction() {
	if len(ed.undo) == 0 {
		ed.status = "NOTHING TO UNDO"
		return
	}
	current, err := ed.snapshot()
	if err != nil {
		ed.status = "UNDO FAILED: " + err.Error()
		return
	}
	data := ed.undo[len(ed.undo)-1]
	ed.undo = ed.undo[:len(ed.undo)-1]
	if err := ed.restoreSnapshot(data); err != nil {
		ed.status = "UNDO FAILED: " + err.Error()
		return
	}
	ed.redo = append(ed.redo, current)
	ed.status = "UNDO"
}

func (ed *editorState) redoAction() {
	if len(ed.redo) == 0 {
		ed.status = "NOTHING TO REDO"
		return
	}
	current, err := ed.snapshot()
	if err != nil {
		ed.status = "REDO FAILED: " + err.Error()
		return
	}
	data := ed.redo[len(ed.redo)-1]
	ed.redo = ed.redo[:len(ed.redo)-1]
	if err := ed.restoreSnapshot(data); err != nil {
		ed.status = "REDO FAILED: " + err.Error()
		return
	}
	ed.undo = append(ed.undo, current)
	ed.status = "REDO"
}

func (ed *editorState) cycleSelection(dir int) {
	entCount := len(ed.level.Entities)
	tileCount := len(ed.level.Tiles)
	total := entCount + tileCount
	if total == 0 {
		ed.selected = -1
		ed.selectedTile = -1
		ed.status = "NO PLACED OBJECTS"
		return
	}
	current := -1
	if ed.selected >= 0 && ed.selected < entCount {
		current = ed.selected
	} else if ed.selectedTile >= 0 && ed.selectedTile < tileCount {
		current = entCount + ed.selectedTile
	}
	var next int
	if current < 0 {
		if dir >= 0 {
			next = 0
		} else {
			next = total - 1
		}
	} else {
		next = (current + dir + total) % total
	}
	if next < entCount {
		ed.selected = next
		ed.selectedTile = -1
		e := ed.level.Entities[ed.selected]
		ed.status = fmt.Sprintf("SELECTED %s (%s)", e.ID, e.Type)
	} else {
		ed.selected = -1
		ed.selectedTile = next - entCount
		t := ed.level.Tiles[ed.selectedTile]
		ed.status = fmt.Sprintf("SELECTED TILE %s (%s)", t.ID, t.Kind)
	}
}

func (ed *editorState) deleteSelected() {
	if ed.selectedTile >= 0 && ed.selectedTile < len(ed.level.Tiles) {
		ed.pushUndo()
		id := ed.level.Tiles[ed.selectedTile].ID
		ed.level.Tiles = append(ed.level.Tiles[:ed.selectedTile], ed.level.Tiles[ed.selectedTile+1:]...)
		if ed.selectedTile >= len(ed.level.Tiles) {
			ed.selectedTile = len(ed.level.Tiles) - 1
		}
		ed.dirty = true
		ed.sceneDirty = true
		ed.status = "DELETED TILE " + id
		return
	}
	if ed.selected < 0 || ed.selected >= len(ed.level.Entities) {
		return
	}
	ed.pushUndo()
	id := ed.level.Entities[ed.selected].ID
	ed.level.Entities = append(ed.level.Entities[:ed.selected], ed.level.Entities[ed.selected+1:]...)
	if ed.selected >= len(ed.level.Entities) {
		ed.selected = len(ed.level.Entities) - 1
	}
	ed.dirty = true
	ed.status = "DELETED " + id
}

func (ed *editorState) cloneSelected() {
	pos := ed.snappedPlacement()
	if ed.selectedTile >= 0 && ed.selectedTile < len(ed.level.Tiles) {
		ed.pushUndo()
		src := ed.level.Tiles[ed.selectedTile]
		clone := src
		clone.ID = nextTileID(ed.level, src.Kind)
		clone.Position = levels.Vec3{pos.X, pos.Y, pos.Z}
		if src.Light != nil {
			lightCopy := *src.Light
			clone.Light = &lightCopy
		}
		ed.level.Tiles = append(ed.level.Tiles, clone)
		ed.selectedTile = len(ed.level.Tiles) - 1
		ed.selected = -1
		ed.dirty = true
		ed.sceneDirty = true
		ed.status = "CLONED TILE " + src.ID + " -> " + clone.ID
		return
	}
	if ed.selected < 0 || ed.selected >= len(ed.level.Entities) {
		ed.status = "NOTHING SELECTED"
		return
	}
	ed.pushUndo()
	src := ed.level.Entities[ed.selected]
	clone := src
	clone.ID = nextEntityID(ed.level, src.Type)
	clone.Transform.Position = levels.Vec3{pos.X, pos.Y, pos.Z}
	clone.Transform.Rotation = levels.Euler{0, ed.snappedYawDeg(), 0}
	if len(src.Properties) > 0 {
		clone.Properties = append(json.RawMessage(nil), src.Properties...)
	}
	ed.level.Entities = append(ed.level.Entities, clone)
	ed.selected = len(ed.level.Entities) - 1
	ed.selectedTile = -1
	ed.dirty = true
	ed.status = "CLONED " + src.ID + " -> " + clone.ID
}

func (ed *editorState) placeFromPalette(entry editorPaletteEntry) {
	if entry.IsTile {
		if entry.Type == levels.TileLight {
			ed.placeLightTile(entry.LightType, entry.LightVisible)
		} else {
			ed.placeTile(entry.Type)
		}
		return
	}
	ed.placeEntity(entry.Type)
}

func (ed *editorState) placeTile(kind string) {
	if kind == levels.TileLight {
		ed.placeLightTile(levels.LightWarm, false)
		return
	}
	cell := ed.snappedPlacement()
	pos := levels.Vec3{cell.X, cell.Y, cell.Z}
	rotY := float32(0)
	if kind == levels.TileRamp {
		rotY = ed.snappedTileYawDeg()
	}
	for i := range ed.level.Tiles {
		if ed.level.Tiles[i].Position == pos && ed.level.Tiles[i].Kind != levels.TileLight {
			ed.pushUndo()
			ed.level.Tiles[i].Kind = kind
			ed.level.Tiles[i].Rotation = levels.Euler{0, rotY, 0}
			ed.selectedTile = i
			ed.selected = -1
			ed.dirty = true
			ed.sceneDirty = true
			ed.status = fmt.Sprintf("UPDATED TILE %s (%s) AT %.0f %.0f %.0f", ed.level.Tiles[i].ID, kind, cell.X, cell.Y, cell.Z)
			return
		}
	}
	ed.pushUndo()
	id := nextTileID(ed.level, kind)
	tile := levels.TileSpec{
		ID:       id,
		Kind:     kind,
		Position: pos,
		Rotation: levels.Euler{0, rotY, 0},
	}
	ed.level.Tiles = append(ed.level.Tiles, tile)
	ed.selectedTile = len(ed.level.Tiles) - 1
	ed.selected = -1
	ed.dirty = true
	ed.sceneDirty = true
	ed.status = fmt.Sprintf("PLACED TILE %s (%s) AT %.0f %.0f %.0f", id, kind, cell.X, cell.Y, cell.Z)
}

func (ed *editorState) placeLightTile(lightType string, visible bool) {
	if !levels.ValidLightType(lightType) {
		lightType = levels.LightWarm
	}
	cell := ed.snappedPlacement()
	pos := levels.Vec3{cell.X, cell.Y, cell.Z}
	light := levels.DefaultTileLight(lightType, visible)
	for i := range ed.level.Tiles {
		if ed.level.Tiles[i].Position == pos && ed.level.Tiles[i].Kind == levels.TileLight {
			ed.pushUndo()
			ed.level.Tiles[i].Light = &light
			ed.level.Tiles[i].Rotation = levels.Euler{}
			ed.selectedTile = i
			ed.selected = -1
			ed.dirty = true
			ed.sceneDirty = true
			ed.status = fmt.Sprintf("UPDATED LIGHT %s (%s) AT %.0f %.0f %.0f", ed.level.Tiles[i].ID, editorLightMeta(lightType, visible).Display, cell.X, cell.Y, cell.Z)
			return
		}
	}
	ed.pushUndo()
	id := nextTileID(ed.level, levels.TileLight)
	tile := levels.TileSpec{
		ID:       id,
		Kind:     levels.TileLight,
		Position: pos,
		Rotation: levels.Euler{},
		Light:    &light,
	}
	ed.level.Tiles = append(ed.level.Tiles, tile)
	ed.selectedTile = len(ed.level.Tiles) - 1
	ed.selected = -1
	ed.dirty = true
	ed.sceneDirty = true
	ed.status = fmt.Sprintf("PLACED LIGHT %s (%s) AT %.0f %.0f %.0f", id, editorLightMeta(lightType, visible).Display, cell.X, cell.Y, cell.Z)
}

func (ed *editorState) placeEntity(typeName string) {
	pos := ed.snappedPlacement()
	props, err := defaultPropsForType(typeName, ed.level, pos)
	if err != nil {
		ed.status = "PLACE ERROR: " + err.Error()
		return
	}
	ed.pushUndo()
	id := nextEntityID(ed.level, typeName)
	e := levels.EntitySpec{
		ID:   id,
		Type: typeName,
		Transform: levels.TransformSpec{
			Position: levels.Vec3{pos.X, pos.Y, pos.Z},
			Rotation: levels.Euler{0, ed.snappedYawDeg(), 0},
		},
		Properties: props,
	}
	ed.level.Entities = append(ed.level.Entities, e)
	ed.selected = len(ed.level.Entities) - 1
	ed.selectedTile = -1
	ed.dirty = true
	ed.status = fmt.Sprintf("PLACED %s (%s) AT %.0f %.0f %.0f", id, typeName, pos.X, pos.Y, pos.Z)
}

func (ed *editorState) snappedPlacement() maths.Vec3 {
	p := ed.cam.position.Add(ed.cam.forward().Scale(ed.placeDist))
	return snapVec(p, levels.GridSize)
}

func (ed *editorState) snappedYawDeg() float32 {
	const step = 15 * maths.DegToRad
	snapped := float32(math.Round(float64(ed.cam.yaw)/float64(step))) * step
	return snapped / maths.DegToRad
}

func (ed *editorState) snappedTileYawDeg() float32 {
	deg := float64(ed.cam.yaw * maths.RadToDeg)
	snapped := math.Mod(math.Round(deg/90)*90, 360)
	if snapped < 0 {
		snapped += 360
	}
	return float32(snapped)
}

// snapVec floors to the containing grid cell minimum, so the hovered tile,
// tile preview, and placed building block occupy exactly the same cell.
func snapVec(v maths.Vec3, grid float32) maths.Vec3 {
	if grid <= 0 {
		return v
	}
	return maths.V3(
		float32(math.Floor(float64(v.X/grid)))*grid,
		float32(math.Floor(float64(v.Y/grid)))*grid,
		float32(math.Floor(float64(v.Z/grid)))*grid,
	)
}

func nextEntityID(level *levels.Level, typeName string) string {
	used := make(map[string]bool, len(level.Entities))
	for _, e := range level.Entities {
		used[e.ID] = true
	}
	for n := 1; n < 10000; n++ {
		id := fmt.Sprintf("%s_%02d", typeName, n)
		if !used[id] {
			return id
		}
	}
	return fmt.Sprintf("%s_%d", typeName, len(level.Entities)+1)
}

func nextTileID(level *levels.Level, kind string) string {
	used := make(map[string]bool, len(level.Tiles))
	for _, t := range level.Tiles {
		used[t.ID] = true
	}
	prefix := "tile_" + kind
	for n := 1; n < 100000; n++ {
		id := fmt.Sprintf("%s_%04d", prefix, n)
		if !used[id] {
			return id
		}
	}
	return fmt.Sprintf("%s_%d", prefix, len(level.Tiles)+1)
}

func defaultPropsForType(typeName string, level *levels.Level, pos maths.Vec3) (json.RawMessage, error) {
	box := &levels.Vec3{2, 3, 2}
	var props any
	switch typeName {
	case "keen_spawn":
		slot := 1
		used := make(map[int]bool)
		for _, e := range level.Entities {
			if e.Type != "keen_spawn" {
				continue
			}
			if p, err := levels.DecodeEntityProps[levels.SpawnProps](e); err == nil && p.Slot > 0 {
				used[p.Slot] = true
			}
		}
		for candidate := 1; candidate <= 4; candidate++ {
			if !used[candidate] {
				slot = candidate
				break
			}
		}
		props = levels.SpawnProps{Slot: slot}
	case "yorp_spawn", "garg_spawn", "vorticon_spawn":
		props = levels.EmptyProps{}
	case "checkpoint":
		props = levels.CheckpointProps{VolumeProps: levels.VolumeProps{Size: box}}
	case "level_exit", "exit":
		props = levels.ExitProps{VolumeProps: levels.VolumeProps{Size: box}}
	case "sublevel_door":
		props = levels.SublevelDoorProps{VolumeProps: levels.VolumeProps{Size: box}}
	case "transport_door":
		// A freshly placed door is a one-way portal whose default exit sits one
		// grid cell in front of it. Link it to another door in the property
		// editor for a paired portal.
		start := levels.Vec3{pos.X, pos.Y, pos.Z}
		props = levels.TransportDoorProps{
			VolumeProps:    levels.VolumeProps{Size: box},
			TargetPosition: &start,
			ExitPosition:   &start,
			Cooldown:       1,
		}
	case "key_door":
		size := &levels.Vec3{1, 3, 1}
		props = levels.KeyDoorProps{VolumeProps: levels.VolumeProps{Size: size}, Key: "blue"}
	case "switch":
		link := ""
		for _, e := range level.Entities {
			if e.Type == "key_door" || e.Type == "elevator" {
				link = e.ID
				break
			}
		}
		if link == "" {
			return nil, fmt.Errorf("switch needs a key_door or elevator target in the level")
		}
		size := &levels.Vec3{1, 2, 1}
		props = levels.SwitchProps{VolumeProps: levels.VolumeProps{Size: size}, Link: link, Cooldown: 0.5}
	case "elevator":
		size := &levels.Vec3{2, 1, 2}
		props = levels.ElevatorProps{
			VolumeProps: levels.VolumeProps{Size: size},
			Path:        []levels.ElevatorWaypoint{{Position: levels.Vec3{pos.X, pos.Y + 3, pos.Z}, Wait: 0.5}},
			Activation:  levels.ElevatorActivationRider,
			Mode:        levels.ElevatorModePingPong,
			Speed:       3, Wait: 0.5,
		}
	default:
		return nil, fmt.Errorf("unsupported editor entity type %q", typeName)
	}
	data, err := json.Marshal(props)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// ---- property editor -------------------------------------------------------

func (ed *editorState) openProperties() error {
	if ed.selectedTile >= 0 && ed.selectedTile < len(ed.level.Tiles) {
		ed.propertyTile = true
		ed.fields = tilePropFields(ed.level.Tiles[ed.selectedTile])
		ed.fieldActive = 0
		return nil
	}
	if ed.selected < 0 || ed.selected >= len(ed.level.Entities) {
		return errors.New("nothing selected")
	}
	ed.propertyTile = false
	fields, err := entityPropFields(ed.level.Entities[ed.selected])
	if err != nil {
		return err
	}
	ed.fields = fields
	ed.fieldActive = 0
	return nil
}

func tilePropFields(t levels.TileSpec) []editorField {
	fields := []editorField{
		{Key: "px", Label: "TILE POSITION X", Value: fmtFloat(t.Position[0]), Kind: edFieldFloat},
		{Key: "py", Label: "TILE POSITION Y", Value: fmtFloat(t.Position[1]), Kind: edFieldFloat},
		{Key: "pz", Label: "TILE POSITION Z", Value: fmtFloat(t.Position[2]), Kind: edFieldFloat},
	}
	if t.Kind == levels.TileLight {
		l := levels.DefaultTileLight(levels.LightWarm, false)
		if t.Light != nil {
			l = *t.Light
		}
		visible := "NO"
		if l.Visible {
			visible = "YES"
		}
		return append(fields,
			editorField{Key: "light_type", Label: "LIGHT TYPE (WARM/COOL/ALIEN)", Value: l.Type, Kind: edFieldText},
			editorField{Key: "light_visible", Label: "VISIBLE LAMP BLOCK", Value: visible, Kind: edFieldBool},
			editorField{Key: "light_r", Label: "LIGHT COLOR R", Value: fmtFloat(l.Color[0]), Kind: edFieldFloat},
			editorField{Key: "light_g", Label: "LIGHT COLOR G", Value: fmtFloat(l.Color[1]), Kind: edFieldFloat},
			editorField{Key: "light_b", Label: "LIGHT COLOR B", Value: fmtFloat(l.Color[2]), Kind: edFieldFloat},
			editorField{Key: "light_intensity", Label: "LIGHT INTENSITY", Value: fmtFloat(l.Intensity), Kind: edFieldFloat},
			editorField{Key: "light_range", Label: "LIGHT RANGE (GRID MULTIPLE)", Value: fmtFloat(l.Range), Kind: edFieldFloat},
		)
	}
	return append(fields,
		editorField{Key: "ry", Label: "ROTATION Y (0/90/180/270)", Value: fmtFloat(t.Rotation[1]), Kind: edFieldFloat},
		editorField{Key: "kind", Label: "TILE KIND (FLOOR/WALL/RAMP/COVER/TUNNEL/HIGH/HAZARD/PLATFORM/POLE)", Value: t.Kind, Kind: edFieldText},
	)
}

func (ed *editorState) applyTileProperties() error {
	if ed.selectedTile < 0 || ed.selectedTile >= len(ed.level.Tiles) {
		return errors.New("no tile selected")
	}
	tile := ed.level.Tiles[ed.selectedTile]
	vals := make(map[string]string, len(ed.fields))
	for _, f := range ed.fields {
		vals[f.Key] = strings.TrimSpace(f.Value)
	}
	parse := func(key string) (float32, error) {
		v, err := strconv.ParseFloat(strings.TrimSpace(vals[key]), 32)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return 0, fmt.Errorf("%s must be a number", key)
		}
		return float32(v), nil
	}
	px, err := parse("px")
	if err != nil {
		return err
	}
	py, err := parse("py")
	if err != nil {
		return err
	}
	pz, err := parse("pz")
	if err != nil {
		return err
	}
	tile.Position = levels.Vec3{px, py, pz}
	if !levels.GridVec3World(tile.Position) {
		return fmt.Errorf("tile must be on the %.2fm grid", levels.GridSize)
	}
	if tile.Kind == levels.TileLight {
		lightType := strings.ToLower(vals["light_type"])
		if !levels.ValidLightType(lightType) {
			return fmt.Errorf("light type must be warm, cool, or alien")
		}
		r, err := parse("light_r")
		if err != nil {
			return err
		}
		g, err := parse("light_g")
		if err != nil {
			return err
		}
		b, err := parse("light_b")
		if err != nil {
			return err
		}
		intensity, err := parse("light_intensity")
		if err != nil {
			return err
		}
		lightRange, err := parse("light_range")
		if err != nil {
			return err
		}
		tile.Light = &levels.TileLightConfig{
			Type:      lightType,
			Visible:   parseYesNo(vals["light_visible"]),
			Color:     levels.RGB{r, g, b},
			Intensity: intensity,
			Range:     lightRange,
		}
	} else {
		ry, err := parse("ry")
		if err != nil {
			return err
		}
		kind := strings.ToLower(vals["kind"])
		if !levels.ValidTileKind(kind) || kind == levels.TileLight {
			return fmt.Errorf("unknown solid tile kind %q", kind)
		}
		if !levels.GridRotationY(ry) {
			return fmt.Errorf("tile rotation must use 90 degree steps")
		}
		tile.Kind = kind
		tile.Rotation = levels.Euler{0, ry, 0}
		tile.Light = nil
	}
	copyLevel := *ed.level
	copyTiles := append([]levels.TileSpec(nil), ed.level.Tiles...)
	copyTiles[ed.selectedTile] = tile
	copyLevel.Tiles = copyTiles
	if err := copyLevel.Validate(ed.lib.Resolver, ed.lib.Registry); err != nil {
		return err
	}
	ed.pushUndo()
	ed.level.Tiles[ed.selectedTile] = tile
	ed.dirty = true
	ed.sceneDirty = true
	ed.status = "UPDATED TILE " + tile.ID
	return nil
}

func (ed *editorState) handlePropertiesUI(in uiInput, w, h float32) (close, apply bool) {
	if in.pressed(keyEscape) {
		return true, false
	}
	n := len(ed.fields)
	applyR, cancelR := editorPropButtonRects(w, h, n)
	if in.pressed(keyTab) || in.pressed(keyDown) {
		if n > 0 {
			ed.fieldActive = (ed.fieldActive + 1) % n
		}
	}
	if in.pressed(keyUp) {
		if n > 0 {
			ed.fieldActive = (ed.fieldActive + n - 1) % n
		}
	}
	if in.Clicked {
		rects := editorPropFieldRects(w, h, n)
		for i, r := range rects {
			if r.contains(in.ClickX, in.ClickY) {
				ed.fieldActive = i
			}
		}
		if applyR.contains(in.ClickX, in.ClickY) {
			apply = true
		}
		if cancelR.contains(in.ClickX, in.ClickY) {
			close = true
		}
	}
	if n > 0 && ed.fieldActive >= 0 && ed.fieldActive < n {
		f := &ed.fields[ed.fieldActive]
		if f.Kind == edFieldBool {
			if in.pressed(keyLeft) || in.pressed(keyRight) || in.pressed(int(' ')) {
				f.Value = toggleYesNo(f.Value)
			}
		} else {
			editFieldLoose(&f.Value, in, f.Kind)
		}
	}
	if in.pressed(keyEnter) {
		apply = true
	}
	return close, apply
}

func editFieldLoose(value *string, in uiInput, kind edFieldKind) {
	if in.pressed(keyBackspace) {
		runes := []rune(*value)
		if len(runes) > 0 {
			*value = string(runes[:len(runes)-1])
		}
	}
	for _, r := range in.Text {
		if r < 32 || r > 126 {
			continue
		}
		allowed := true
		switch kind {
		case edFieldInt:
			allowed = r >= '0' && r <= '9'
		case edFieldFloat, edFieldOptionalFloat:
			allowed = (r >= '0' && r <= '9') || r == '.' || r == '-' || r == '+'
		case edFieldText:
		default:
			allowed = false
		}
		if !allowed {
			continue
		}
		if len([]rune(*value)) >= 32 {
			break
		}
		*value += string(r)
	}
}

func toggleYesNo(v string) string {
	if parseYesNo(v) {
		return "NO"
	}
	return "YES"
}

func parseYesNo(v string) bool {
	v = strings.ToUpper(strings.TrimSpace(v))
	return v == "YES" || v == "TRUE" || v == "ON" || v == "1"
}

func fmtFloat(v float32) string {
	s := strconv.FormatFloat(float64(v), 'f', 3, 32)
	s = strings.TrimRight(s, "0")
	s = strings.TrimRight(s, ".")
	if s == "-0" || s == "" {
		return "0"
	}
	return s
}

func appendVolumeFields(fields []editorField, v levels.VolumeProps) []editorField {
	size, radius := v.ResolveVolume(levels.Vec3{2, 3, 2})
	return append(fields,
		editorField{Key: "size_x", Label: "TRIGGER SIZE X", Value: fmtFloat(size[0]), Kind: edFieldFloat},
		editorField{Key: "size_y", Label: "TRIGGER SIZE Y", Value: fmtFloat(size[1]), Kind: edFieldFloat},
		editorField{Key: "size_z", Label: "TRIGGER SIZE Z", Value: fmtFloat(size[2]), Kind: edFieldFloat},
		editorField{Key: "radius", Label: "TRIGGER RADIUS (0 = BOX)", Value: fmtFloat(radius), Kind: edFieldFloat},
	)
}

func entityPropFields(e levels.EntitySpec) ([]editorField, error) {
	fields := []editorField{
		{Key: "px", Label: "POSITION X", Value: fmtFloat(e.Transform.Position[0]), Kind: edFieldFloat},
		{Key: "py", Label: "POSITION Y", Value: fmtFloat(e.Transform.Position[1]), Kind: edFieldFloat},
		{Key: "pz", Label: "POSITION Z", Value: fmtFloat(e.Transform.Position[2]), Kind: edFieldFloat},
		{Key: "ry", Label: "ROTATION Y (DEG)", Value: fmtFloat(e.Transform.Rotation[1]), Kind: edFieldFloat},
	}
	switch e.Type {
	case "keen_spawn":
		props, err := levels.DecodeEntityProps[levels.SpawnProps](e)
		if err != nil {
			return nil, err
		}
		fields = append(fields, editorField{Key: "slot", Label: "CO-OP SLOT (1-4)", Value: strconv.Itoa(props.Slot), Kind: edFieldInt})
	case "yorp_spawn", "garg_spawn", "vorticon_spawn":
		// Only the transform fields are editable.
	case "checkpoint":
		props, err := levels.DecodeEntityProps[levels.CheckpointProps](e)
		if err != nil {
			return nil, err
		}
		fields = appendVolumeFields(fields, props.VolumeProps)
		val := "NO"
		if props.SavesState() {
			val = "YES"
		}
		fields = append(fields, editorField{Key: "save_state", Label: "SAVE STATE ON TOUCH", Value: val, Kind: edFieldBool})
	case "exit", "level_exit":
		props, err := levels.DecodeEntityProps[levels.ExitProps](e)
		if err != nil {
			return nil, err
		}
		fields = append(fields, editorField{Key: "target_level", Label: "TARGET LEVEL (BLANK = END)", Value: props.TargetLevel, Kind: edFieldText})
		fields = appendVolumeFields(fields, props.VolumeProps)
	case "sublevel_door":
		props, err := levels.DecodeEntityProps[levels.SublevelDoorProps](e)
		if err != nil {
			return nil, err
		}
		fields = append(fields,
			editorField{Key: "target_level", Label: "TARGET LEVEL", Value: props.TargetLevel, Kind: edFieldText},
			editorField{Key: "target_spawn", Label: "TARGET SPAWN ID", Value: props.TargetSpawn, Kind: edFieldText},
			editorField{Key: "return_spawn", Label: "RETURN SPAWN ID", Value: props.ReturnSpawn, Kind: edFieldText},
		)
		fields = appendVolumeFields(fields, props.VolumeProps)
	case "transport_door":
		props, err := levels.DecodeEntityProps[levels.TransportDoorProps](e)
		if err != nil {
			return nil, err
		}
		tx, ty, tz := "", "", ""
		if props.TargetPosition != nil {
			tx = fmtFloat(props.TargetPosition[0])
			ty = fmtFloat(props.TargetPosition[1])
			tz = fmtFloat(props.TargetPosition[2])
		}
		try := ""
		if props.TargetRotation != nil {
			try = fmtFloat(props.TargetRotation[1])
		}
		ex, ey, ez, ery := "", "", "", ""
		if props.ExitPosition != nil {
			ex, ey, ez = fmtFloat(props.ExitPosition[0]), fmtFloat(props.ExitPosition[1]), fmtFloat(props.ExitPosition[2])
		}
		if props.ExitRotation != nil {
			ery = fmtFloat(props.ExitRotation[1])
		}
		fields = append(fields,
			editorField{Key: "link", Label: "LINKED DOOR ID (PAIRED PORTAL)", Value: props.Link, Kind: edFieldText},
			editorField{Key: "exit_x", Label: "OWN EXIT X (OR ARRIVAL HERE)", Value: ex, Kind: edFieldOptionalFloat},
			editorField{Key: "exit_y", Label: "EXIT Y (FEET)", Value: ey, Kind: edFieldOptionalFloat},
			editorField{Key: "exit_z", Label: "EXIT Z", Value: ez, Kind: edFieldOptionalFloat},
			editorField{Key: "exit_ry", Label: "EXIT FACING YAW", Value: ery, Kind: edFieldOptionalFloat},
			editorField{Key: "target_x", Label: "ONE-WAY TARGET X (NO LINK)", Value: tx, Kind: edFieldOptionalFloat},
			editorField{Key: "target_y", Label: "TARGET Y", Value: ty, Kind: edFieldOptionalFloat},
			editorField{Key: "target_z", Label: "TARGET Z", Value: tz, Kind: edFieldOptionalFloat},
			editorField{Key: "target_ry", Label: "TARGET FACING YAW", Value: try, Kind: edFieldOptionalFloat},
			editorField{Key: "cooldown", Label: "COOLDOWN SECONDS", Value: fmtFloat(props.Cooldown), Kind: edFieldFloat},
		)
		fields = appendVolumeFields(fields, props.VolumeProps)
	case "key_door":
		props, err := levels.DecodeEntityProps[levels.KeyDoorProps](e)
		if err != nil {
			return nil, err
		}
		fields = append(fields, editorField{Key: "key", Label: "KEY COLOR (BLUE/YELLOW/RED/GREEN)", Value: props.Key, Kind: edFieldText})
		fields = appendVolumeFields(fields, props.VolumeProps)
	case "switch":
		props, err := levels.DecodeEntityProps[levels.SwitchProps](e)
		if err != nil {
			return nil, err
		}
		once := "NO"
		if props.Once {
			once = "YES"
		}
		fields = append(fields,
			editorField{Key: "link", Label: "LINKED DOOR/ELEVATOR ID", Value: props.Link, Kind: edFieldText},
			editorField{Key: "cooldown", Label: "COOLDOWN SECONDS", Value: fmtFloat(props.Cooldown), Kind: edFieldFloat},
			editorField{Key: "once", Label: "ONE-SHOT SWITCH", Value: once, Kind: edFieldBool},
		)
		fields = appendVolumeFields(fields, props.VolumeProps)
	case "elevator":
		props, err := levels.DecodeEntityProps[levels.ElevatorProps](e)
		if err != nil {
			return nil, err
		}
		first := props.TargetPosition
		extra := ""
		if len(props.Path) > 0 {
			first = props.Path[0].Position
			parts := make([]string, 0, len(props.Path)-1)
			for _, wp := range props.Path[1:] {
				parts = append(parts, fmt.Sprintf("%s,%s,%s", fmtFloat(wp.Position[0]), fmtFloat(wp.Position[1]), fmtFloat(wp.Position[2])))
			}
			extra = strings.Join(parts, ";")
		}
		activation := props.Activation
		if activation == "" {
			activation = levels.ElevatorActivationRider
		}
		mode := props.Mode
		if mode == "" {
			mode = levels.ElevatorModePingPong
		}
		fields = append(fields,
			editorField{Key: "target_x", Label: "WAYPOINT 1 X", Value: fmtFloat(first[0]), Kind: edFieldFloat},
			editorField{Key: "target_y", Label: "WAYPOINT 1 Y", Value: fmtFloat(first[1]), Kind: edFieldFloat},
			editorField{Key: "target_z", Label: "WAYPOINT 1 Z", Value: fmtFloat(first[2]), Kind: edFieldFloat},
			editorField{Key: "extra_path", Label: "MORE WAYPOINTS X,Y,Z;X,Y,Z", Value: extra, Kind: edFieldText},
			editorField{Key: "activation", Label: "ACTIVATION RIDER/SWITCH/AUTO", Value: activation, Kind: edFieldText},
			editorField{Key: "mode", Label: "MODE PING_PONG/LOOP", Value: mode, Kind: edFieldText},
			editorField{Key: "speed", Label: "SPEED METRES/SEC", Value: fmtFloat(props.Speed), Kind: edFieldFloat},
			editorField{Key: "wait", Label: "END WAIT SECONDS", Value: fmtFloat(props.Wait), Kind: edFieldFloat},
		)
		fields = appendVolumeFields(fields, props.VolumeProps)
	default:
		return nil, fmt.Errorf("entity type %q has no editable properties", e.Type)
	}
	return fields, nil
}

func (ed *editorState) applyProperties() error {
	if ed.propertyTile {
		return ed.applyTileProperties()
	}
	if ed.selected < 0 || ed.selected >= len(ed.level.Entities) {
		return errors.New("no entity selected")
	}
	e := ed.level.Entities[ed.selected]
	vals := make(map[string]string, len(ed.fields))
	for _, f := range ed.fields {
		vals[f.Key] = strings.TrimSpace(f.Value)
	}
	floatVal := func(key string) (float32, error) {
		v, err := strconv.ParseFloat(strings.TrimSpace(vals[key]), 32)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return 0, fmt.Errorf("%s must be a number", key)
		}
		return float32(v), nil
	}
	optFloat := func(key string) (*float32, error) {
		s := strings.TrimSpace(vals[key])
		if s == "" {
			return nil, nil
		}
		v, err := strconv.ParseFloat(s, 32)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, fmt.Errorf("%s must be a number or blank", key)
		}
		f := float32(v)
		return &f, nil
	}
	px, err := floatVal("px")
	if err != nil {
		return err
	}
	py, err := floatVal("py")
	if err != nil {
		return err
	}
	pz, err := floatVal("pz")
	if err != nil {
		return err
	}
	ry, err := floatVal("ry")
	if err != nil {
		return err
	}
	e.Transform.Position = levels.Vec3{px, py, pz}
	e.Transform.Rotation[1] = ry

	volumeFrom := func(old levels.VolumeProps) (levels.VolumeProps, error) {
		radius, err := floatVal("radius")
		if err != nil {
			return old, err
		}
		vp := levels.VolumeProps{Offset: old.Offset}
		if radius > 0 {
			vp.Radius = radius
		} else {
			sx, err := floatVal("size_x")
			if err != nil {
				return old, err
			}
			sy, err := floatVal("size_y")
			if err != nil {
				return old, err
			}
			sz, err := floatVal("size_z")
			if err != nil {
				return old, err
			}
			size := levels.Vec3{sx, sy, sz}
			vp.Size = &size
		}
		return vp, nil
	}

	switch e.Type {
	case "keen_spawn":
		slot, err := strconv.Atoi(vals["slot"])
		if err != nil || slot < 1 || slot > 4 {
			return errors.New("slot must be between 1 and 4")
		}
		e.Properties, _ = json.Marshal(levels.SpawnProps{Slot: slot})
	case "yorp_spawn", "garg_spawn", "vorticon_spawn":
		e.Properties = json.RawMessage(`{}`)
	case "checkpoint":
		old, err := levels.DecodeEntityProps[levels.CheckpointProps](e)
		if err != nil {
			return err
		}
		vp, err := volumeFrom(old.VolumeProps)
		if err != nil {
			return err
		}
		save := parseYesNo(vals["save_state"])
		e.Properties, _ = json.Marshal(levels.CheckpointProps{VolumeProps: vp, SaveState: &save})
	case "exit", "level_exit":
		old, err := levels.DecodeEntityProps[levels.ExitProps](e)
		if err != nil {
			return err
		}
		vp, err := volumeFrom(old.VolumeProps)
		if err != nil {
			return err
		}
		e.Properties, _ = json.Marshal(levels.ExitProps{VolumeProps: vp, TargetLevel: vals["target_level"]})
	case "sublevel_door":
		old, err := levels.DecodeEntityProps[levels.SublevelDoorProps](e)
		if err != nil {
			return err
		}
		vp, err := volumeFrom(old.VolumeProps)
		if err != nil {
			return err
		}
		if vals["target_level"] == "" {
			return errors.New("sublevel door needs a target level")
		}
		e.Properties, _ = json.Marshal(levels.SublevelDoorProps{
			VolumeProps: vp, TargetLevel: vals["target_level"],
			TargetSpawn: vals["target_spawn"], ReturnSpawn: vals["return_spawn"],
		})
	case "transport_door":
		old, err := levels.DecodeEntityProps[levels.TransportDoorProps](e)
		if err != nil {
			return err
		}
		vp, err := volumeFrom(old.VolumeProps)
		if err != nil {
			return err
		}
		tx, err := optFloat("target_x")
		if err != nil {
			return err
		}
		ty, err := optFloat("target_y")
		if err != nil {
			return err
		}
		tz, err := optFloat("target_z")
		if err != nil {
			return err
		}
		try, err := optFloat("target_ry")
		if err != nil {
			return err
		}
		ex, err := optFloat("exit_x")
		if err != nil {
			return err
		}
		ey, err := optFloat("exit_y")
		if err != nil {
			return err
		}
		ez, err := optFloat("exit_z")
		if err != nil {
			return err
		}
		ery, err := optFloat("exit_ry")
		if err != nil {
			return err
		}
		count := 0
		for _, p := range []*float32{tx, ty, tz} {
			if p != nil {
				count++
			}
		}
		if count != 0 && count != 3 {
			return errors.New("target position needs X, Y and Z (or leave all blank)")
		}
		ecount := 0
		for _, p := range []*float32{ex, ey, ez} {
			if p != nil {
				ecount++
			}
		}
		if ecount != 0 && ecount != 3 {
			return errors.New("exit position needs X, Y and Z (or leave all blank)")
		}
		cooldown, err := floatVal("cooldown")
		if err != nil || cooldown < 0 {
			return errors.New("cooldown must be zero or positive")
		}
		props := levels.TransportDoorProps{VolumeProps: vp, Link: vals["link"], Cooldown: cooldown}
		if ecount == 3 {
			pos := levels.Vec3{*ex, *ey, *ez}
			props.ExitPosition = &pos
		}
		if ery != nil {
			rot := levels.Euler{0, *ery, 0}
			props.ExitRotation = &rot
		}
		// Link takes precedence; stale one-way fields left in the form are ignored.
		if props.Link == "" {
			if count == 3 {
				pos := levels.Vec3{*tx, *ty, *tz}
				props.TargetPosition = &pos
			}
			if try != nil {
				rot := levels.Euler{0, *try, 0}
				props.TargetRotation = &rot
			}
		}
		if props.Link == "" && props.TargetPosition == nil {
			return errors.New("door needs a link or a one-way target position")
		}
		e.Properties, _ = json.Marshal(props)
	case "key_door":
		old, err := levels.DecodeEntityProps[levels.KeyDoorProps](e)
		if err != nil {
			return err
		}
		vp, err := volumeFrom(old.VolumeProps)
		if err != nil {
			return err
		}
		key := strings.ToLower(vals["key"])
		if !levels.ValidKeyColor(key) {
			return errors.New("key must be blue, yellow, red, or green")
		}
		e.Properties, _ = json.Marshal(levels.KeyDoorProps{VolumeProps: vp, Key: key})
	case "switch":
		old, err := levels.DecodeEntityProps[levels.SwitchProps](e)
		if err != nil {
			return err
		}
		vp, err := volumeFrom(old.VolumeProps)
		if err != nil {
			return err
		}
		cooldown, err := floatVal("cooldown")
		if err != nil || cooldown < 0 {
			return errors.New("cooldown must be zero or positive")
		}
		if vals["link"] == "" {
			return errors.New("switch needs a linked door or elevator")
		}
		e.Properties, _ = json.Marshal(levels.SwitchProps{
			VolumeProps: vp, Link: vals["link"], Cooldown: cooldown, Once: parseYesNo(vals["once"]),
		})
	case "elevator":
		old, err := levels.DecodeEntityProps[levels.ElevatorProps](e)
		if err != nil {
			return err
		}
		vp, err := volumeFrom(old.VolumeProps)
		if err != nil {
			return err
		}
		tx, err := floatVal("target_x")
		if err != nil {
			return err
		}
		ty, err := floatVal("target_y")
		if err != nil {
			return err
		}
		tz, err := floatVal("target_z")
		if err != nil {
			return err
		}
		speed, err := floatVal("speed")
		if err != nil || speed < 0 {
			return errors.New("speed must be zero or positive")
		}
		wait, err := floatVal("wait")
		if err != nil || wait < 0 {
			return errors.New("wait must be zero or positive")
		}
		path := []levels.ElevatorWaypoint{{Position: levels.Vec3{tx, ty, tz}, Wait: wait}}
		if raw := strings.TrimSpace(vals["extra_path"]); raw != "" {
			for _, entry := range strings.Split(raw, ";") {
				parts := strings.Split(strings.TrimSpace(entry), ",")
				if len(parts) != 3 {
					return errors.New("extra waypoints use X,Y,Z;X,Y,Z")
				}
				var xyz [3]float32
				for i := range parts {
					v, perr := strconv.ParseFloat(strings.TrimSpace(parts[i]), 32)
					if perr != nil {
						return errors.New("extra waypoint has a non-numeric coordinate")
					}
					xyz[i] = float32(v)
				}
				path = append(path, levels.ElevatorWaypoint{Position: levels.Vec3{xyz[0], xyz[1], xyz[2]}, Wait: wait})
			}
		}
		activation := strings.ToLower(strings.TrimSpace(vals["activation"]))
		if activation == "" {
			activation = levels.ElevatorActivationRider
		}
		switch activation {
		case levels.ElevatorActivationRider, levels.ElevatorActivationSwitch, levels.ElevatorActivationAuto:
		default:
			return errors.New("activation must be rider, switch, or auto")
		}
		mode := strings.ToLower(strings.TrimSpace(vals["mode"]))
		if mode == "" {
			mode = levels.ElevatorModePingPong
		}
		switch mode {
		case levels.ElevatorModePingPong, levels.ElevatorModeLoop:
		default:
			return errors.New("mode must be ping_pong or loop")
		}
		e.Properties, _ = json.Marshal(levels.ElevatorProps{
			VolumeProps: vp, Path: path, Activation: activation, Mode: mode, Speed: speed, Wait: wait,
		})
	default:
		return fmt.Errorf("entity type %q has no editable properties", e.Type)
	}

	// Validate the whole level on a copy before committing.
	copyLevel := *ed.level
	copyEntities := append([]levels.EntitySpec(nil), ed.level.Entities...)
	copyEntities[ed.selected] = e
	copyLevel.Entities = copyEntities
	if err := copyLevel.Validate(ed.lib.Resolver, ed.lib.Registry); err != nil {
		return err
	}
	ed.pushUndo()
	ed.level.Entities[ed.selected] = e
	ed.dirty = true
	ed.status = "UPDATED " + e.ID
	return nil
}

// ---- editor UI drawing -----------------------------------------------------

func (ed *editorState) drawOverlay(b *ui.Batch, w, h float32, vp maths.Mat4, palette []editorPaletteEntry) {
	forward := ed.cam.forward()
	previewActive := ed.modal == editorModalNone && ed.palette >= 0 && ed.palette < len(palette)
	var previewPos maths.Vec3
	if previewActive {
		previewPos = ed.snappedPlacement()
	}

	// Draw existing trigger volumes first so markers/labels sit on top.
	for i, e := range ed.level.Entities {
		if center, size, ok := entityTriggerBox(e); ok {
			meta := editorEntityMeta(e.Type)
			color := ui.RGBA(meta.Color.R, meta.Color.G, meta.Color.B, 0.42)
			if i == ed.selected {
				color = ui.RGBA(0.98, 0.72, 0.24, 0.85)
			}
			drawWireBox(b, vp, ed.cam.position, forward, w, h, center, size, color)
		}
	}

	half := levels.GridSize * 0.5
	cellCenter := previewPos.Add(maths.V3(half, half, half))

	// Highlight the hovered grid tile/block under the placement cursor.
	if previewActive {
		drawFilledBox(b, vp, ed.cam.position, forward, w, h, cellCenter, maths.V3(levels.GridSize, levels.GridSize, levels.GridSize),
			ui.RGBA(0.22, 0.72, 0.90, 0.13), ui.RGBA(0.45, 0.92, 1.0, 0.95))
	}

	// Selected tile highlight.
	if ed.selectedTile >= 0 && ed.selectedTile < len(ed.level.Tiles) {
		t := ed.level.Tiles[ed.selectedTile]
		tc := t.Position.Vector().Add(maths.V3(half, half, half))
		drawWireBox(b, vp, ed.cam.position, forward, w, h, tc, maths.V3(levels.GridSize, levels.GridSize, levels.GridSize), ui.ColorGold)
	}

	// Light tile markers (editor-only overlays; transparent lights otherwise
	// have no visible geometry at all).
	for i, t := range ed.level.Tiles {
		if t.Kind != levels.TileLight || t.Light == nil {
			continue
		}
		meta := editorLightMeta(t.Light.Type, t.Light.Visible)
		color := meta.Color
		if i == ed.selectedTile {
			color = ui.ColorGold
		}
		center := t.Position.Vector().Add(maths.V3(half, half, half))
		edge := ui.RGBA(color.R, color.G, color.B, 0.88)
		drawWireBox(b, vp, ed.cam.position, forward, w, h, center, maths.V3(levels.GridSize, levels.GridSize, levels.GridSize), edge)
		if sx, sy, ok := projectWorld(vp, ed.cam.position, forward, center, w, h); ok {
			b.Rect(sx-4, sy-4, 8, 8, ui.RGBA(color.R, color.G, color.B, 0.45))
			b.Outline(sx-4, sy-4, 8, 8, 1.5, color)
			vis := "HIDDEN"
			if t.Light.Visible {
				vis = "VISIBLE"
			}
			b.Text(sx+8, sy-6, 1.25, fmt.Sprintf("%s %s", strings.ToUpper(t.Light.Type), vis), color)
		}
	}

	// Existing entity markers.
	for i, e := range ed.level.Entities {
		pos := e.Transform.Position.Vector()
		sx, sy, ok := projectWorld(vp, ed.cam.position, forward, pos, w, h)
		if !ok {
			continue
		}
		color := editorEntityColor(e.Type)
		size := float32(10)
		if i == ed.selected {
			color = ui.ColorGold
			size = 15
		}
		b.Rect(sx-size*0.5, sy-size*0.5, size, size, ui.RGBA(color.R, color.G, color.B, 0.30))
		b.Outline(sx-size*0.5, sy-size*0.5, size, size, 2, color)
		label := e.ID
		if i == ed.selected {
			label = "> " + label + " [" + e.Type + "]"
		}
		b.Text(sx+size*0.5+6, sy-7, 1.6, label, color)
	}

	// Elevator routes and portal exit gateways as world-projected guides.
	drawGuide := func(from, to maths.Vec3, color ui.Color, labelA, labelB string) {
		ax, ay, aok := projectWorld(vp, ed.cam.position, forward, from, w, h)
		bx, by, bok := projectWorld(vp, ed.cam.position, forward, to, w, h)
		if !aok || !bok {
			return
		}
		b.Line(ax, ay, bx, by, 2, color)
		b.Outline(bx-4, by-4, 8, 8, 1.5, color)
		if labelB != "" {
			b.Text(bx+7, by-6, 1.25, labelB, color)
		}
		_ = labelA
	}
	for _, e := range ed.level.Entities {
		switch e.Type {
		case "elevator":
			props, err := levels.DecodeEntityProps[levels.ElevatorProps](e)
			if err != nil {
				continue
			}
			prev := e.Transform.Position.Vector().Add(props.OffsetVector().Vector())
			if len(props.Path) > 0 {
				for i, wp := range props.Path {
					next := wp.Position.Vector()
					drawGuide(prev, next, ui.RGBA(0.45, 0.86, 1.0, 0.9), "", fmt.Sprintf("%s WP%d", e.ID, i+1))
					prev = next
				}
			} else {
				drawGuide(prev, props.TargetPosition.Vector(), ui.RGBA(0.45, 0.86, 1.0, 0.9), "", e.ID+" WP1")
			}
		case "transport_door":
			props, err := levels.DecodeEntityProps[levels.TransportDoorProps](e)
			if err != nil {
				continue
			}
			doorPos := e.Transform.Position.Vector()
			if props.ExitPosition != nil {
				drawGuide(doorPos, props.ExitPosition.Vector(), ui.RGBA(0.80, 0.56, 1.0, 0.9), "", e.ID+" EXIT")
			}
			if props.TargetPosition != nil {
				drawGuide(doorPos, props.TargetPosition.Vector(), ui.RGBA(0.98, 0.64, 0.32, 0.9), "", e.ID+" TARGET")
			}
		}
	}

	// Ghost preview of the selected palette item at the hovered tile.
	if previewActive {
		entry := palette[ed.palette]
		meta := entry.Info
		color := meta.Color
		previewCenter := previewPos
		previewSize := meta.Footprint
		if entry.IsTile {
			previewCenter = cellCenter
			previewSize = maths.V3(levels.GridSize, levels.GridSize, levels.GridSize)
		}
		if previewSize.X > 0 || previewSize.Y > 0 || previewSize.Z > 0 {
			if entry.Type == levels.TileLight && !entry.LightVisible {
				// Transparent light preview: outline only so it reads as a light source
				// with no rendered block.
				drawWireBox(b, vp, ed.cam.position, forward, w, h, previewCenter, previewSize,
					ui.RGBA(color.R, color.G, color.B, 0.95))
			} else {
				faceAlpha := float32(0.20)
				if entry.Type == levels.TileLight && entry.LightVisible {
					faceAlpha = 0.38
				}
				drawFilledBox(b, vp, ed.cam.position, forward, w, h, previewCenter, previewSize,
					ui.RGBA(color.R, color.G, color.B, faceAlpha), ui.RGBA(color.R, color.G, color.B, 0.95))
			}
		}
		if sx, sy, ok := projectWorld(vp, ed.cam.position, forward, previewCenter, w, h); ok {
			b.Outline(sx-9, sy-9, 18, 18, 2, color)
			b.Line(sx-14, sy, sx+14, sy, 2, color)
			b.Line(sx, sy-14, sx, sy+14, 2, color)
			label := fmt.Sprintf("[%d] %s  %s %s  DIST %.1fm  GRID %.2fm",
				ed.palette+1, meta.Display, meta.Shape, meta.SizeLabel, ed.placeDist, levels.GridSize)
			b.Text(sx+14, sy+8, 1.7, label, color)
		}
	}

	// Crosshair.
	b.Rect(w*0.5-1, h*0.5-1, 2, 2, ui.RGBA(0.9, 1, 1, 0.75))

	// Top-left editor status panel.
	sidebarX := editorSidebarRect(w, h).X
	topW := float32(720)
	if limit := sidebarX - 36; topW > limit {
		topW = limit
	}
	drawPanel(b, 18, 16, topW, 78)
	dirty := ""
	if ed.dirty {
		dirty = " *UNSAVED*"
	}
	b.Text(32, 26, 2.3, fmt.Sprintf("EDITOR  %s  \"%s\"%s", ed.level.ID, ed.level.Name, dirty), ui.ColorWhite)
	palName := "NONE"
	if ed.palette >= 0 && ed.palette < len(palette) {
		palName = palette[ed.palette].Info.Display
	}
	b.Text(32, 56, 1.8, fmt.Sprintf("STYLE %s   PALETTE [%d] %s   GRID %.2fm (FIXED)   DIST %.1fm", ed.level.Style, ed.palette+1, palName, levels.GridSize, ed.placeDist), ui.ColorLine)

	// Right-hand palette/selection sidebar.
	ed.drawSidebar(b, w, h, palette)

	if ed.showHelp {
		lines := []string{
			"WASD FLY  MOUSE LOOK  Q/E DOWN/UP  SHIFT BOOST  WHEEL PLACE DIST  SHIFT+WHEEL PALETTE",
			"1-9 PALETTE  F/ENTER/LMB PLACE  TAB/[ ] SELECT  R PROPERTIES  C CLONE  DEL DELETE",
			"CTRL+S SAVE  CTRL+Z/Y UNDO/REDO  P PLAYTEST  ESC MENU  H HIDE HELP",
		}
		ph := float32(22 + len(lines)*22)
		helpW := float32(890)
		if limit := sidebarX - 36; helpW > limit {
			helpW = limit
		}
		drawPanel(b, 18, h-ph-16, helpW, ph)
		for i, line := range lines {
			b.Text(30, h-ph+2+float32(i)*22, 1.55, line, ui.ColorDim)
		}
	}

	if ed.status != "" {
		msgW := ui.TextWidth(ed.status, 1.9) + 36
		maxW := w - 390
		if msgW > maxW {
			msgW = maxW
		}
		cx := (sidebarX - 18) * 0.5
		if cx < 120 {
			cx = w * 0.5
		}
		b.Rect(cx-msgW*0.5, h-56, msgW, 34, ui.RGBA(0.02, 0.03, 0.05, 0.82))
		b.Outline(cx-msgW*0.5, h-56, msgW, 34, 1, ui.RGBA(0.25, 0.36, 0.44, 0.8))
		b.TextCentered(cx, h-49, 1.9, ed.status, ui.ColorGold)
	}
}

func editorSidebarRect(w, h float32) uiRect {
	width := float32(334)
	if width > w*0.34 {
		width = w * 0.34
	}
	if width < 250 {
		width = 250
	}
	return uiRect{X: w - width - 18, Y: 16, W: width, H: h - 32}
}

func (ed *editorState) drawSidebar(b *ui.Batch, w, h float32, palette []editorPaletteEntry) {
	p := editorSidebarRect(w, h)
	drawPanel(b, p.X, p.Y, p.W, p.H)
	b.Text(p.X+16, p.Y+12, 2.1, "PALETTE / TILES", ui.ColorWhite)
	b.TextRight(p.X+p.W-14, p.Y+17, 1.2, "SHIFT+WHEEL", ui.ColorDim)
	rowsArea := p.H - 42 - 185
	maxRows := int(rowsArea / 29)
	if maxRows < 5 {
		maxRows = 5
	}
	if maxRows > len(palette) {
		maxRows = len(palette)
	}
	if ed.palette < ed.paletteScroll {
		ed.paletteScroll = ed.palette
	}
	if ed.palette >= ed.paletteScroll+maxRows {
		ed.paletteScroll = ed.palette - maxRows + 1
	}
	if ed.paletteScroll > len(palette)-maxRows {
		ed.paletteScroll = len(palette) - maxRows
	}
	if ed.paletteScroll < 0 {
		ed.paletteScroll = 0
	}
	y := p.Y + 42
	for n := 0; n < maxRows && ed.paletteScroll+n < len(palette); n++ {
		i := ed.paletteScroll + n
		entry := palette[i]
		selected := i == ed.palette
		row := uiRect{X: p.X + 10, Y: y, W: p.W - 20, H: 27}
		if selected {
			b.Rect(row.X, row.Y, row.W, row.H, ui.RGBA(0.14, 0.32, 0.36, 0.95))
			b.Outline(row.X, row.Y, row.W, row.H, 1, ui.ColorLine)
		} else {
			b.Rect(row.X, row.Y, row.W, row.H, ui.RGBA(0.04, 0.06, 0.09, 0.85))
			b.Outline(row.X, row.Y, row.W, row.H, 1, ui.RGBA(0.18, 0.24, 0.30, 0.8))
		}
		meta := entry.Info
		b.Rect(row.X+8, row.Y+6, 15, 15, ui.RGBA(meta.Color.R, meta.Color.G, meta.Color.B, 0.35))
		b.Outline(row.X+8, row.Y+6, 15, 15, 2, meta.Color)
		nameColor := ui.ColorWhite
		if selected {
			nameColor = ui.ColorGold
		}
		prefix := "  "
		if i < 9 {
			prefix = fmt.Sprintf("%d ", i+1)
		}
		b.Text(row.X+29, row.Y+6, 1.45, prefix+meta.Display, nameColor)
		b.TextRight(row.X+row.W-8, row.Y+7, 1.05, meta.Shape+" "+meta.SizeLabel, ui.ColorDim)
		y += 29
	}
	if len(palette) > maxRows {
		b.TextRight(p.X+p.W-14, y+2, 1.05, fmt.Sprintf("%d-%d / %d", ed.paletteScroll+1, ed.paletteScroll+maxRows, len(palette)), ui.ColorDim)
		y += 14
	}
	// Divider.
	b.Rect(p.X+14, y+4, p.W-28, 1, ui.RGBA(0.25, 0.36, 0.44, 0.8))
	y += 16
	b.Text(p.X+16, y, 1.7, "SELECTED", ui.ColorDim)
	y += 24
	if ed.selectedTile >= 0 && ed.selectedTile < len(ed.level.Tiles) {
		t := ed.level.Tiles[ed.selectedTile]
		meta := editorTileMeta(t)
		b.Rect(p.X+18, y, 15, 15, ui.RGBA(meta.Color.R, meta.Color.G, meta.Color.B, 0.35))
		b.Outline(p.X+18, y, 15, 15, 2, meta.Color)
		b.Text(p.X+40, y-2, 1.6, t.ID, ui.ColorGold)
		y += 22
		b.Text(p.X+18, y, 1.3, fmt.Sprintf("%s  %s  %s", meta.Display, meta.Shape, meta.SizeLabel), ui.ColorWhite)
		y += 18
		b.Text(p.X+18, y, 1.25, fmt.Sprintf("POS  %.0f  %.0f  %.0f", t.Position[0], t.Position[1], t.Position[2]), ui.ColorDim)
		y += 17
		if t.Kind == levels.TileLight && t.Light != nil {
			vis := "HIDDEN"
			if t.Light.Visible {
				vis = "VISIBLE"
			}
			b.Text(p.X+18, y, 1.25, fmt.Sprintf("%s %s", strings.ToUpper(t.Light.Type), vis), ui.ColorDim)
			y += 17
			b.Text(p.X+18, y, 1.25, fmt.Sprintf("RGB %.2f %.2f %.2f", t.Light.Color[0], t.Light.Color[1], t.Light.Color[2]), ui.ColorDim)
			y += 17
			b.Text(p.X+18, y, 1.25, fmt.Sprintf("INT %.1f  RANGE %.0f", t.Light.Intensity, t.Light.Range), ui.ColorDim)
			y += 17
		} else {
			b.Text(p.X+18, y, 1.25, fmt.Sprintf("ROT Y %.0f", t.Rotation[1]), ui.ColorDim)
			y += 17
		}
	} else if ed.selected >= 0 && ed.selected < len(ed.level.Entities) {
		e := ed.level.Entities[ed.selected]
		meta := editorEntityMeta(e.Type)
		b.Rect(p.X+18, y, 15, 15, ui.RGBA(meta.Color.R, meta.Color.G, meta.Color.B, 0.35))
		b.Outline(p.X+18, y, 15, 15, 2, meta.Color)
		b.Text(p.X+40, y-2, 1.6, e.ID, ui.ColorGold)
		y += 22
		b.Text(p.X+18, y, 1.3, fmt.Sprintf("%s  %s  %s", meta.Display, meta.Shape, meta.SizeLabel), ui.ColorWhite)
		y += 18
		b.Text(p.X+18, y, 1.25, fmt.Sprintf("POS  %.0f  %.0f  %.0f", e.Transform.Position[0], e.Transform.Position[1], e.Transform.Position[2]), ui.ColorDim)
		y += 17
		b.Text(p.X+18, y, 1.25, fmt.Sprintf("ROT Y %.0f", e.Transform.Rotation[1]), ui.ColorDim)
		y += 17
		if _, size, ok := entityTriggerBox(e); ok {
			b.Text(p.X+18, y, 1.25, fmt.Sprintf("VOL  %.0f x %.0f x %.0f", size.X, size.Y, size.Z), ui.ColorDim)
			y += 17
		}
	} else {
		b.Text(p.X+18, y, 1.3, "NONE", ui.ColorDim)
		y += 19
		b.Text(p.X+18, y, 1.15, "TAB / [ ] CYCLES OBJECTS", ui.ColorDim)
		y += 19
	}
	b.Text(p.X+16, p.Y+p.H-22, 1.2, fmt.Sprintf("%d ENTITIES   %d TILES", len(ed.level.Entities), len(ed.level.Tiles)), ui.ColorDim)
}

func editorEntityColor(typeName string) ui.Color {
	return editorEntityMeta(typeName).Color
}

func entityTriggerBox(e levels.EntitySpec) (center, size maths.Vec3, ok bool) {
	var vp levels.VolumeProps
	switch e.Type {
	case "checkpoint":
		p, err := levels.DecodeEntityProps[levels.CheckpointProps](e)
		if err != nil {
			return maths.Vec3{}, maths.Vec3{}, false
		}
		vp = p.VolumeProps
	case "exit", "level_exit":
		p, err := levels.DecodeEntityProps[levels.ExitProps](e)
		if err != nil {
			return maths.Vec3{}, maths.Vec3{}, false
		}
		vp = p.VolumeProps
	case "sublevel_door":
		p, err := levels.DecodeEntityProps[levels.SublevelDoorProps](e)
		if err != nil {
			return maths.Vec3{}, maths.Vec3{}, false
		}
		vp = p.VolumeProps
	case "transport_door":
		p, err := levels.DecodeEntityProps[levels.TransportDoorProps](e)
		if err != nil {
			return maths.Vec3{}, maths.Vec3{}, false
		}
		vp = p.VolumeProps
	default:
		return maths.Vec3{}, maths.Vec3{}, false
	}
	sz, radius := vp.ResolveVolume(levels.Vec3{2, 3, 2})
	center = e.Transform.Position.Vector().Add(vp.OffsetVector().Vector())
	if radius > 0 {
		d := radius * 2
		return center, maths.V3(d, d, d), true
	}
	return center, sz.Vector(), true
}

func defaultPreviewSize(typeName string) (maths.Vec3, bool) {
	fp := editorEntityMeta(typeName).Footprint
	if fp.X <= 0 && fp.Y <= 0 && fp.Z <= 0 {
		return maths.Vec3{}, false
	}
	return fp, true
}

func projectWorld(vp maths.Mat4, camPos, forward, pos maths.Vec3, w, h float32) (float32, float32, bool) {
	to := pos.Sub(camPos)
	if to.Dot(forward) <= 0.05 {
		return 0, 0, false
	}
	ndc := vp.TransformPoint(pos)
	if ndc.Z < 0 || ndc.Z > 1 {
		return 0, 0, false
	}
	x := (ndc.X*0.5 + 0.5) * w
	y := (ndc.Y*0.5 + 0.5) * h
	if x < -120 || x > w+120 || y < -120 || y > h+120 {
		return 0, 0, false
	}
	return x, y, true
}

func boxCorners(center, size maths.Vec3) [8]maths.Vec3 {
	hx, hy, hz := size.X*0.5, size.Y*0.5, size.Z*0.5
	return [8]maths.Vec3{
		center.Add(maths.V3(-hx, -hy, -hz)), center.Add(maths.V3(hx, -hy, -hz)),
		center.Add(maths.V3(hx, -hy, hz)), center.Add(maths.V3(-hx, -hy, hz)),
		center.Add(maths.V3(-hx, hy, -hz)), center.Add(maths.V3(hx, hy, -hz)),
		center.Add(maths.V3(hx, hy, hz)), center.Add(maths.V3(-hx, hy, hz)),
	}
}

func drawWireBox(b *ui.Batch, vp maths.Mat4, camPos, forward maths.Vec3, w, h float32, center, size maths.Vec3, color ui.Color) {
	if size.X <= 0 && size.Y <= 0 && size.Z <= 0 {
		return
	}
	corners := boxCorners(center, size)
	edges := [12][2]int{
		{0, 1}, {1, 2}, {2, 3}, {3, 0},
		{4, 5}, {5, 6}, {6, 7}, {7, 4},
		{0, 4}, {1, 5}, {2, 6}, {3, 7},
	}
	var pts [8][2]float32
	var ok [8]bool
	for i, c := range corners {
		pts[i][0], pts[i][1], ok[i] = projectWorld(vp, camPos, forward, c, w, h)
	}
	for _, e := range edges {
		if ok[e[0]] && ok[e[1]] {
			b.Line(pts[e[0]][0], pts[e[0]][1], pts[e[1]][0], pts[e[1]][1], 1.5, color)
		}
	}
}

// drawFilledBox draws translucent projected cube faces followed by a crisp
// wireframe outline. Used for the hovered grid tile highlight and entity
// placement ghost.
func drawFilledBox(b *ui.Batch, vp maths.Mat4, camPos, forward maths.Vec3, w, h float32, center, size maths.Vec3, faceColor, edgeColor ui.Color) {
	if size.X <= 0 || size.Y <= 0 || size.Z <= 0 {
		return
	}
	corners := boxCorners(center, size)
	var pts [8][2]float32
	var ok [8]bool
	for i, c := range corners {
		pts[i][0], pts[i][1], ok[i] = projectWorld(vp, camPos, forward, c, w, h)
	}
	// Draw the far/back faces first, then near/top faces so the translucent
	// overlap reads as a solid block from most angles.
	faces := [6][4]int{
		{4, 5, 6, 7}, // top
		{0, 1, 5, 4}, // -Z
		{3, 2, 6, 7}, // +Z
		{0, 3, 7, 4}, // -X
		{1, 2, 6, 5}, // +X
		{0, 1, 2, 3}, // bottom
	}
	for _, f := range faces {
		if ok[f[0]] && ok[f[1]] && ok[f[2]] && ok[f[3]] {
			b.Quad(pts[f[0]], pts[f[1]], pts[f[2]], pts[f[3]], faceColor)
		}
	}
	edges := [12][2]int{
		{0, 1}, {1, 2}, {2, 3}, {3, 0},
		{4, 5}, {5, 6}, {6, 7}, {7, 4},
		{0, 4}, {1, 5}, {2, 6}, {3, 7},
	}
	for _, e := range edges {
		if ok[e[0]] && ok[e[1]] {
			b.Line(pts[e[0]][0], pts[e[0]][1], pts[e[1]][0], pts[e[1]][1], 2, edgeColor)
		}
	}
}

func editorPauseButtonRect(w, h float32, index int) uiRect {
	bw, bh := float32(320), float32(50)
	x := w*0.5 - bw*0.5
	y := h*0.5 - 42 + float32(index)*62
	return uiRect{X: x, Y: y, W: bw, H: bh}
}

func (ed *editorState) drawPauseModal(b *ui.Batch, w, h, mouseX, mouseY float32) {
	b.Rect(0, 0, w, h, ui.RGBA(0.01, 0.02, 0.035, 0.62))
	pw, ph := float32(460), float32(340)
	px, py := w*0.5-pw*0.5, h*0.5-ph*0.5
	drawPanel(b, px, py, pw, ph)
	b.TextCentered(w*0.5, py+22, 4.5, "EDITOR PAUSED", ui.ColorWhite)
	b.TextCentered(w*0.5, py+72, 1.6, "CTRL+S SAVES ANYTIME WHILE FLYING", ui.ColorDim)
	labels := []string{"RESUME", "SAVE", "BACK TO LEVELS"}
	for i, label := range labels {
		r := editorPauseButtonRect(w, h, i)
		hovered := i == ed.pauseSel || r.contains(mouseX, mouseY)
		drawButton(b, r, label, hovered, 2.4)
	}
	if ed.status != "" {
		b.TextCentered(w*0.5, py+ph-34, 1.6, ed.status, ui.ColorGold)
	}
}

func editorPropPanelRect(w, h float32, n int) uiRect {
	ph := float32(86 + n*34 + 68)
	if ph > h-30 {
		ph = h - 30
	}
	return uiRect{X: w*0.5 - 390, Y: h*0.5 - ph*0.5, W: 780, H: ph}
}

func editorPropFieldRects(w, h float32, n int) []uiRect {
	panel := editorPropPanelRect(w, h, n)
	rects := make([]uiRect, n)
	for i := range rects {
		y := panel.Y + 78 + float32(i)*34
		rects[i] = uiRect{X: panel.X + 300, Y: y, W: panel.W - 330, H: 28}
	}
	return rects
}

func editorPropButtonRects(w, h float32, n int) (apply, cancel uiRect) {
	panel := editorPropPanelRect(w, h, n)
	y := panel.Y + panel.H - 58
	return uiRect{X: w*0.5 - 230, Y: y, W: 210, H: 40},
		uiRect{X: w*0.5 + 20, Y: y, W: 210, H: 40}
}

func (ed *editorState) drawPropertiesModal(b *ui.Batch, w, h, mouseX, mouseY float32) {
	b.Rect(0, 0, w, h, ui.RGBA(0.01, 0.02, 0.035, 0.68))
	n := len(ed.fields)
	panel := editorPropPanelRect(w, h, n)
	drawPanel(b, panel.X, panel.Y, panel.W, panel.H)
	title := "ENTITY PROPERTIES"
	if ed.propertyTile && ed.selectedTile >= 0 && ed.selectedTile < len(ed.level.Tiles) {
		t := ed.level.Tiles[ed.selectedTile]
		title = fmt.Sprintf("TILE %s  (%s)", t.ID, t.Kind)
	} else if ed.selected >= 0 && ed.selected < len(ed.level.Entities) {
		e := ed.level.Entities[ed.selected]
		title = fmt.Sprintf("ENTITY %s  (%s)", e.ID, e.Type)
	}
	b.TextCentered(w*0.5, panel.Y+18, 3, title, ui.ColorWhite)
	b.TextCentered(w*0.5, panel.Y+52, 1.5, "TAB/UP/DOWN FIELD   TYPE TO EDIT   ENTER APPLY   ESC CANCEL", ui.ColorDim)
	rects := editorPropFieldRects(w, h, n)
	for i, f := range ed.fields {
		y := panel.Y + 78 + float32(i)*34
		labelColor := ui.ColorWhite
		if i == ed.fieldActive {
			labelColor = ui.ColorGold
		}
		b.Text(panel.X+28, y+6, 1.7, f.Label, labelColor)
		r := rects[i]
		border := ui.RGB(0.30, 0.36, 0.44)
		if i == ed.fieldActive {
			border = ui.ColorLine
		}
		b.Rect(r.X, r.Y, r.W, r.H, ui.RGBA(0.02, 0.035, 0.055, 0.96))
		b.Outline(r.X, r.Y, r.W, r.H, 2, border)
		shown := f.Value
		if i == ed.fieldActive && f.Kind != edFieldBool {
			shown += "_"
		}
		b.Text(r.X+10, r.Y+7, 1.7, shown, ui.ColorWhite)
	}
	if ed.propError != "" {
		b.TextCentered(w*0.5, panel.Y+panel.H-80, 1.5, ed.propError, ui.ColorRed)
	}
	applyR, cancelR := editorPropButtonRects(w, h, n)
	drawButton(b, applyR, "APPLY", applyR.contains(mouseX, mouseY), 2.2)
	drawButton(b, cancelR, "CANCEL", cancelR.contains(mouseX, mouseY), 2.2)
}
