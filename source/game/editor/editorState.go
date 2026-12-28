package editor

import maths "gokeen/engine/mathematics"
import "gokeen/engine/ui"
import gameharness "gokeen/game/harness"
import "gokeen/game/harness/editoradapter"
import gameui "gokeen/game/presentation/ui"
import "gokeen/game/scripting"
import "gokeen/harness"
import "gokeen/levels"
import "encoding/json"
import "errors"
import "fmt"
import "math"
import "strconv"
import "strings"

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

	modal         editorModal
	pauseSel      int
	fields        []editorField
	fieldActive   int
	propError     string
	propertyTile  bool
	scriptEdit    bool
	scriptSlot    int
	objectiveEdit bool
	objectiveSlot int
}

func (ed *editorState) handleKey(key int, keys map[int]bool, palette []editorPaletteEntry, open_modal func(editorModal)) editorKeyAction {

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
				open_modal(editorModalProperties)
			}
		} else {
			ed.status = "NOTHING SELECTED"
		}

	case 'j':
		ed.openScriptFields()
		open_modal(editorModalScripts)

	case 'o':
		ed.openObjectiveFields()
		open_modal(editorModalObjectives)

	case 'c':
		ed.cloneSelected()

	case 'h':
		ed.showHelp = ed.showHelp == false

	case 'm':
		ed.pushUndo()
		switch ed.level.EffectiveMode() {

		case levels.ModeArena:
			ed.level.Mode = levels.ModeCoop

		case levels.ModeCoop:
			ed.level.Mode = levels.ModeCampaign

		default:
			ed.level.Mode = levels.ModeArena

		}
		ed.dirty = true
		ed.status = "MODE " + strings.ToUpper(string(ed.level.Mode))

	case 'v':
		ed.pushUndo()
		current := levels.ViewFirstPerson
		if ed.level.View != nil && ed.level.View.Default != "" {
			current = ed.level.View.Default
		}
		next := levels.ViewThirdPerson
		if current == levels.ViewThirdPerson {
			next = levels.ViewFirstPerson
		}
		toggle := true
		ed.level.View = &levels.ViewSpec{
			Default: next,
			Allowed: []levels.ViewMode{levels.ViewFirstPerson, levels.ViewThirdPerson},
			Toggle:  &toggle,
		}
		ed.dirty = true
		ed.status = "DEFAULT VIEW " + strings.ToUpper(string(next))

	case 'p':
		if shift == false {
			return editorKeyPlaytest
		} else {
			return editorKeyPlaytestStop
		}

	case keyEscape:
		return editorKeyPause

	case 's':
		if ctrl == true {
			ed.save()
		}

	case 'z':
		if ctrl == true {
			if shift == true {
				ed.redoAction()
			} else {
				ed.undoAction()
			}
		}

	case 'y':
		if ctrl == true {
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
	if err == nil {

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

	} else {
		return err
	}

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

	ent_count := len(ed.level.Entities)
	tile_count := len(ed.level.Tiles)
	total := ent_count + tile_count
	if total == 0 {

		ed.selected = -1
		ed.selectedTile = -1
		ed.status = "NO PLACED OBJECTS"
		return

	}
	current := -1
	if ed.selected >= 0 && ed.selected < ent_count {
		current = ed.selected
	} else if ed.selectedTile >= 0 && ed.selectedTile < tile_count {
		current = ent_count + ed.selectedTile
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
	if next < ent_count {

		ed.selected = next
		ed.selectedTile = -1
		e := ed.level.Entities[ed.selected]
		ed.status = fmt.Sprintf("SELECTED %s (%s)", e.ID, e.Type)

	} else {

		ed.selected = -1
		ed.selectedTile = next - ent_count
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

			light_copy := *src.Light
			clone.Light = &light_copy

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

	if entry.IsTile == true {

		if entry.Type == levels.TileLight {
			ed.placeLightTile(entry.LightType, entry.LightVisible)
		} else {
			ed.placeTileVariant(entry.Type, entry.Variant)
		}
		return

	}
	ed.placeEntity(entry.Type)

}

func (ed *editorState) placeTile(kind string) {
	ed.placeTileVariant(kind, "")
}

func (ed *editorState) placeTileVariant(kind, variant string) {

	if kind == levels.TileLight {

		ed.placeLightTile(levels.LightWarm, false)
		return

	}
	cell := ed.snappedPlacement()
	pos := levels.Vec3{cell.X, cell.Y, cell.Z}
	rot_y := float32(0)
	if kind == levels.TileRamp || kind == levels.TilePatPat || variant != "" {
		rot_y = ed.snappedTileYawDeg()
	}
	for i := range ed.level.Tiles {
		if ed.level.Tiles[i].Position == pos && ed.level.Tiles[i].Kind != levels.TileLight {

			ed.pushUndo()
			ed.level.Tiles[i].Kind = kind
			ed.level.Tiles[i].Variant = variant
			ed.level.Tiles[i].Rotation = levels.Euler{0, rot_y, 0}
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
		Variant:  variant,
		Position: pos,
		Rotation: levels.Euler{0, rot_y, 0},
	}
	ed.level.Tiles = append(ed.level.Tiles, tile)
	ed.selectedTile = len(ed.level.Tiles) - 1
	ed.selected = -1
	ed.dirty = true
	ed.sceneDirty = true
	ed.status = fmt.Sprintf("PLACED TILE %s (%s) AT %.0f %.0f %.0f", id, kind, cell.X, cell.Y, cell.Z)

}

func (ed *editorState) placeLightTile(light_type string, is_visible bool) {

	if levels.ValidLightType(light_type) == false {
		light_type = levels.LightWarm
	}
	cell := ed.snappedPlacement()
	pos := levels.Vec3{cell.X, cell.Y, cell.Z}
	light := levels.DefaultTileLight(light_type, is_visible)
	for i := range ed.level.Tiles {
		if ed.level.Tiles[i].Position == pos && ed.level.Tiles[i].Kind == levels.TileLight {

			ed.pushUndo()
			ed.level.Tiles[i].Light = &light
			ed.level.Tiles[i].Rotation = levels.Euler{}
			ed.selectedTile = i
			ed.selected = -1
			ed.dirty = true
			ed.sceneDirty = true
			ed.status = fmt.Sprintf("UPDATED LIGHT %s (%s) AT %.0f %.0f %.0f", ed.level.Tiles[i].ID, editorLightMeta(light_type, is_visible).Display, cell.X, cell.Y, cell.Z)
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
	ed.status = fmt.Sprintf("PLACED LIGHT %s (%s) AT %.0f %.0f %.0f", id, editorLightMeta(light_type, is_visible).Display, cell.X, cell.Y, cell.Z)

}

func (ed *editorState) placeEntity(type_name string) {

	pos := ed.snappedPlacement()
	props, err := defaultPropsForType(type_name, ed.level, pos)
	if err != nil {

		ed.status = "PLACE ERROR: " + err.Error()
		return

	}
	ed.pushUndo()
	id := nextEntityID(ed.level, type_name)
	e := levels.EntitySpec{
		ID:   id,
		Type: type_name,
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
	ed.status = fmt.Sprintf("PLACED %s (%s) AT %.0f %.0f %.0f", id, type_name, pos.X, pos.Y, pos.Z)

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

func (ed *editorState) openProperties() error {

	ed.scriptEdit = false
	ed.objectiveEdit = false
	if ed.selectedTile >= 0 && ed.selectedTile < len(ed.level.Tiles) {

		ed.propertyTile = true
		ed.fields = tilePropFields(ed.level.Tiles[ed.selectedTile])
		ed.fieldActive = 0
		return nil

	}
	if (ed.selected < 0 || ed.selected >= len(ed.level.Entities)) == false {

		ed.propertyTile = false
		fields, err := entityPropFields(ed.level.Entities[ed.selected])
		if err == nil {

			ed.fields = fields
			ed.fieldActive = 0
			return nil

		} else {
			return err
		}

	} else {
		return errors.New("nothing selected")
	}

}

func (ed *editorState) applyTileProperties() error {

	if (ed.selectedTile < 0 || ed.selectedTile >= len(ed.level.Tiles)) == false {

		tile := ed.level.Tiles[ed.selectedTile]
		vals := make(map[string]string, len(ed.fields))
		for _, f := range ed.fields {
			vals[f.Key] = strings.TrimSpace(f.Value)
		}
		parse := func(key string) (float32, error) {

			v, err := strconv.ParseFloat(strings.TrimSpace(vals[key]), 32)
			if (err != nil || math.IsNaN(v) || math.IsInf(v, 0)) == false {
				return float32(v), nil
			} else {
				return 0, fmt.Errorf("editor.editorState.ApplyTileProperties: %s must be a number", key)
			}

		}
		px, err := parse("px")
		if err == nil {

			py, err := parse("py")
			if err == nil {

				pz, err := parse("pz")
				if err == nil {

					tile.Position = levels.Vec3{px, py, pz}
					if levels.GridVec3World(tile.Position) == true {

						if tile.Kind == levels.TileLight {

							light_type := strings.ToLower(vals["light_type"])
							if levels.ValidLightType(light_type) == true {

								r, err := parse("light_r")
								if err == nil {

									g, err := parse("light_g")
									if err == nil {

										b, err := parse("light_b")
										if err == nil {

											intensity, err := parse("light_intensity")
											if err == nil {

												light_range, err := parse("light_range")
												if err == nil {
													tile.Light = &levels.TileLightConfig{
														Type:      light_type,
														Visible:   parseYesNo(vals["light_visible"]),
														Color:     levels.RGBColor{r, g, b},
														Intensity: intensity,
														Range:     light_range,
													}
												} else {
													return err
												}

											} else {
												return err
											}

										} else {
											return err
										}

									} else {
										return err
									}

								} else {
									return err
								}

							} else {
								return fmt.Errorf("editor.editorState.ApplyTileProperties: Light type must be warm, cool, or alien")
							}

						} else {

							ry, err := parse("ry")
							if err == nil {

								kind := strings.ToLower(vals["kind"])
								if levels.ValidTileKind(kind) == false || kind == levels.TileLight {
									return fmt.Errorf("editor.editorState.ApplyTileProperties: Unknown solid tile kind %q", kind)
								} else if levels.GridRotationY(ry) == false {
									return fmt.Errorf("editor.editorState.ApplyTileProperties: Tile rotation must use 90 degree steps")
								} else {

									tile.Kind = kind
									tile.Variant = strings.ToLower(strings.TrimSpace(vals["variant"]))
									tile.Rotation = levels.Euler{0, ry, 0}
									tile.Light = nil

								}

							} else {
								return err
							}

						}
						copy_level := *ed.level
						copy_tiles := append([]levels.TileSpec(nil), ed.level.Tiles...)
						copy_tiles[ed.selectedTile] = tile
						copy_level.Tiles = copy_tiles
						if err := copy_level.Validate(ed.lib.Resolver, ed.lib.Registry); err == nil {

							ed.pushUndo()
							ed.level.Tiles[ed.selectedTile] = tile
							ed.dirty = true
							ed.sceneDirty = true
							ed.status = "UPDATED TILE " + tile.ID
							return nil

						} else {
							return err
						}

					} else {
						return fmt.Errorf("editor.editorState.ApplyTileProperties: Tile must be on the %.2fm grid", levels.GridSize)
					}

				} else {
					return err
				}

			} else {
				return err
			}

		} else {
			return err
		}

	} else {
		return errors.New("no tile selected")
	}

}

func (ed *editorState) handlePropertiesUI(in UIInput, w, h float32) (close, apply bool) {

	if in.pressed(keyEscape) == false {

		n := len(ed.fields)
		apply_r, cancel_r := editorPropButtonRects(w, h, n)
		if (ed.scriptEdit || ed.objectiveEdit) && (in.pressed('[') || in.pressed(']')) {

			delta := 1
			if in.pressed('[') == true {
				delta = -1
			}
			if ed.scriptEdit == true {

				count := len(ed.level.Scripts) + 1
				ed.scriptSlot = (ed.scriptSlot + delta + count) % count
				ed.openScriptFields()

			} else {

				count := len(ed.level.Objectives) + 1
				ed.objectiveSlot = (ed.objectiveSlot + delta + count) % count
				ed.openObjectiveFields()

			}

		}
		if in.pressed(keyTab) || in.pressed(keyDown) {
			if n > 0 {
				ed.fieldActive = (ed.fieldActive + 1) % n
			}
		}
		if in.pressed(keyUp) == true {
			if n > 0 {
				ed.fieldActive = (ed.fieldActive + n - 1) % n
			}
		}
		if in.Clicked == true {

			rects := editorPropFieldRects(w, h, n)
			for i, r := range rects {
				if r.contains(in.ClickX, in.ClickY) == true {
					ed.fieldActive = i
				}
			}
			if apply_r.contains(in.ClickX, in.ClickY) == true {
				apply = true
			}
			if cancel_r.contains(in.ClickX, in.ClickY) == true {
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
		if in.pressed(keyEnter) == true {
			apply = true
		}
		return close, apply

	} else {
		return true, false
	}

}

// openObjectiveFields prepares the modal fields for one level objective.
func (ed *editorState) openObjectiveFields() {

	ed.objectiveEdit = true
	ed.scriptEdit = false
	ed.propertyTile = false
	if ed.objectiveSlot < 0 || ed.objectiveSlot > len(ed.level.Objectives) {
		ed.objectiveSlot = 0
	}
	id := ""
	description := ""
	shared := "NO"
	if ed.objectiveSlot < len(ed.level.Objectives) {

		objective := ed.level.Objectives[ed.objectiveSlot]
		id = objective.ID
		description = objective.Description
		if objective.Shared == true {
			shared = "YES"
		}

	}
	list_parts := make([]string, 0, len(ed.level.Objectives)+1)
	for i, objective := range ed.level.Objectives {
		list_parts = append(list_parts, fmt.Sprintf("%d:%s", i, objective.ID))
	}
	list_parts = append(list_parts, fmt.Sprintf("%d:NEW", len(ed.level.Objectives)))
	ed.fields = []editorField{
		{Key: "objective_slot", Label: "OBJECTIVE SLOT ([] SELECT) " + strings.Join(list_parts, " "), Value: strconv.Itoa(ed.objectiveSlot), Kind: edFieldInt},
		{Key: "objective_id", Label: "OBJECTIVE ID", Value: id, Kind: edFieldText},
		{Key: "objective_description", Label: "OBJECTIVE DESCRIPTION", Value: description, Kind: edFieldText},
		{Key: "objective_shared", Label: "SHARED CO-OP OBJECTIVE", Value: shared, Kind: edFieldBool},
		{Key: "objective_delete", Label: "DELETE THIS OBJECTIVE", Value: "NO", Kind: edFieldBool},
	}
	ed.fieldActive = 0

}

// applyObjective updates, adds, or removes one level objective.
func (ed *editorState) applyObjective() error {

	vals := make(map[string]string, len(ed.fields))
	for _, field := range ed.fields {
		vals[field.Key] = strings.TrimSpace(field.Value)
	}
	slot, err := strconv.Atoi(vals["objective_slot"])
	if (err != nil || slot < 0 || slot > len(ed.level.Objectives)) == false {

		objectives := append([]levels.ObjectiveSpec(nil), ed.level.Objectives...)
		if parseYesNo(vals["objective_delete"]) == true {

			if slot < len(objectives) {
				objectives = append(objectives[:slot], objectives[slot+1:]...)
			} else {
				return errors.New("cannot delete an empty new objective slot")
			}

		} else {

			objective_id := vals["objective_id"]
			if objective_id != "" {

				spec := levels.ObjectiveSpec{
					ID: objective_id, Description: vals["objective_description"],
					Shared: parseYesNo(vals["objective_shared"]),
				}
				if slot == len(objectives) {
					objectives = append(objectives, spec)
				} else {
					objectives[slot] = spec
				}

			} else {
				return errors.New("objective id is required")
			}

		}
		copy_level := *ed.level
		copy_level.Objectives = objectives
		if err := copy_level.Validate(ed.lib.Resolver, ed.lib.Registry); err == nil {

			ed.pushUndo()
			ed.level.Objectives = objectives
			ed.objectiveSlot = slot
			ed.dirty = true
			ed.status = fmt.Sprintf("UPDATED OBJECTIVE SLOT %d", slot)
			return nil

		} else {
			return err
		}

	} else {
		return errors.New("objective slot must be between 0 and the objective count")
	}

}

// openScriptFields prepares the modal fields for editing one level script.
func (ed *editorState) openScriptFields() {

	ed.scriptEdit = true
	ed.propertyTile = false
	if ed.scriptSlot < 0 || ed.scriptSlot > len(ed.level.Scripts) {
		ed.scriptSlot = 0
	}
	id := ""
	module := ""
	if ed.scriptSlot < len(ed.level.Scripts) {

		spec := ed.level.Scripts[ed.scriptSlot]
		id = spec.ID
		module = formatScriptModule(spec.Module)

	}
	list_parts := make([]string, 0, len(ed.level.Scripts)+1)
	for i, spec := range ed.level.Scripts {
		list_parts = append(list_parts, fmt.Sprintf("%d:%s", i, spec.ID))
	}
	list_parts = append(list_parts, fmt.Sprintf("%d:NEW", len(ed.level.Scripts)))
	ed.fields = []editorField{
		{Key: "script_slot", Label: "SCRIPT SLOT ([] SELECT) " + strings.Join(list_parts, " "), Value: strconv.Itoa(ed.scriptSlot), Kind: edFieldInt},
		{Key: "script_id", Label: "SCRIPT ID", Value: id, Kind: edFieldText},
		{Key: "script_module", Label: "MODULE JSON (FORMATTED)", Value: module, Kind: edFieldText},
		{Key: "script_delete", Label: "DELETE THIS SCRIPT", Value: "NO", Kind: edFieldBool},
	}
	ed.fieldActive = 0

}

// applyScriptModule updates or removes one embedded level script module.
func (ed *editorState) applyScriptModule() error {

	vals := make(map[string]string, len(ed.fields))
	for _, field := range ed.fields {
		vals[field.Key] = strings.TrimSpace(field.Value)
	}
	slot, err := strconv.Atoi(vals["script_slot"])
	if (err != nil || slot < 0 || slot > len(ed.level.Scripts)) == false {

		script_id := vals["script_id"]
		module_text := strings.TrimSpace(vals["script_module"])
		delete_script := parseYesNo(vals["script_delete"])
		copy_scripts := append([]levels.ScriptSpec(nil), ed.level.Scripts...)
		old_id := ""
		if slot < len(copy_scripts) {
			old_id = copy_scripts[slot].ID
		}
		if delete_script == true {

			if slot < len(copy_scripts) {
				copy_scripts = append(copy_scripts[:slot], copy_scripts[slot+1:]...)
			} else {
				return errors.New("cannot delete an empty new script slot")
			}

		} else {

			if module_text != "" {

				module, diagnostics := scripting.ValidateModuleJSON([]byte(module_text))
				if len(diagnostics) > 0 {

					parts := make([]string, 0, len(diagnostics))
					for _, diagnostic := range diagnostics {
						parts = append(parts, diagnostic.String())
					}
					return errors.New(strings.Join(parts, "; "))

				}
				if script_id == "" {
					script_id = module.ID
				}
				if module.ID == script_id {

					normalized, _ := json.Marshal(module)
					spec := levels.ScriptSpec{ID: script_id, Module: normalized}
					if slot == len(copy_scripts) {
						copy_scripts = append(copy_scripts, spec)
					} else {
						copy_scripts[slot] = spec
					}

				} else {
					return fmt.Errorf("editor.editorState.ApplyScriptModule: Module id %q does not match script id %q", module.ID, script_id)
				}

			} else {
				return errors.New("module JSON is empty (set DELETE THIS SCRIPT to remove)")
			}

		}
		copy_level := *ed.level
		copy_level.Scripts = copy_scripts
		if delete_script == false && old_id != "" && old_id != script_id && script_id != "" {

			copy_entities := append([]levels.EntitySpec(nil), copy_level.Entities...)
			for i := range copy_entities {
				if copy_entities[i].Script == old_id {
					copy_entities[i].Script = script_id
				}
			}
			copy_level.Entities = copy_entities

		}
		if err := copy_level.Validate(ed.lib.Resolver, ed.lib.Registry); err == nil {

			ed.pushUndo()
			ed.level.Scripts = copy_scripts
			if delete_script == false && old_id != "" && old_id != script_id && script_id != "" {
				for i := range ed.level.Entities {
					if ed.level.Entities[i].Script == old_id {
						ed.level.Entities[i].Script = script_id
					}
				}
			}
			ed.scriptSlot = slot
			ed.dirty = true
			ed.sceneDirty = true
			if delete_script == true {
				ed.status = fmt.Sprintf("DELETED SCRIPT SLOT %d", slot)
			} else {
				ed.status = fmt.Sprintf("UPDATED SCRIPT SLOT %d", slot)
			}
			return nil

		} else {
			return err
		}

	} else {
		return errors.New("script slot must be between 0 and the script count")
	}

}

func (ed *editorState) applyProperties() error {

	if ed.scriptEdit == true {
		return ed.applyScriptModule()
	} else if ed.objectiveEdit == true {
		return ed.applyObjective()
	} else if ed.propertyTile == true {
		return ed.applyTileProperties()
	} else if ed.selected < 0 || ed.selected >= len(ed.level.Entities) {
		return errors.New("no entity selected")
	} else {

		e := ed.level.Entities[ed.selected]
		vals := make(map[string]string, len(ed.fields))
		for _, f := range ed.fields {
			vals[f.Key] = strings.TrimSpace(f.Value)
		}
		float_val := func(key string) (float32, error) {

			v, err := strconv.ParseFloat(strings.TrimSpace(vals[key]), 32)
			if (err != nil || math.IsNaN(v) || math.IsInf(v, 0)) == false {
				return float32(v), nil
			} else {
				return 0, fmt.Errorf("editor.editorState.ApplyProperties: %s must be a number", key)
			}

		}
		opt_float := func(key string) (*float32, error) {

			s := strings.TrimSpace(vals[key])
			if s != "" {

				v, err := strconv.ParseFloat(s, 32)
				if (err != nil || math.IsNaN(v) || math.IsInf(v, 0)) == false {

					f := float32(v)
					return &f, nil

				} else {
					return nil, fmt.Errorf("editor.editorState.ApplyProperties: %s must be a number or blank", key)
				}

			} else {
				return nil, nil
			}

		}
		px, err := float_val("px")
		if err == nil {

			py, err := float_val("py")
			if err == nil {

				pz, err := float_val("pz")
				if err == nil {

					ry, err := float_val("ry")
					if err == nil {

						e.Transform.Position = levels.Vec3{px, py, pz}
						e.Transform.Rotation[1] = ry
						e.Script = strings.TrimSpace(vals["script"])

						volume_from := func(old levels.VolumeProps) (levels.VolumeProps, error) {

							radius, err := float_val("radius")
							if err == nil {

								vp := levels.VolumeProps{Offset: old.Offset}
								if radius > 0 {
									vp.Radius = radius
								} else {

									sx, err := float_val("size_x")
									if err == nil {

										sy, err := float_val("size_y")
										if err == nil {

											sz, err := float_val("size_z")
											if err == nil {

												size := levels.Vec3{sx, sy, sz}
												vp.Size = &size

											} else {
												return old, err
											}

										} else {
											return old, err
										}

									} else {
										return old, err
									}

								}
								return vp, nil

							} else {
								return old, err
							}

						}

						switch e.Type {

						case "spaceship":
							e.Properties, _ = json.Marshal(levels.SpaceshipProps{Wrecked: parseYesNo(vals["wrecked"])})

						case "keen_spawn":
							slot, err := strconv.Atoi(vals["slot"])
							if err != nil || slot < 1 || slot > 4 {
								return errors.New("slot must be between 1 and 4")
							} else if ed.level.EffectiveMode() == levels.ModeCampaign && slot != 1 {
								return errors.New("campaign mode only supports one player spawn slot (slot 1)")
							} else {
								e.Properties, _ = json.Marshal(levels.SpawnProps{Slot: slot})
							}

						case "yorp_spawn", "garg_spawn", "vorticon_spawn", "vorticon_guard_spawn", "vorticon_grunt_spawn", "vorticon_ninja_spawn", "vorticon_woman_spawn", "vorticon_elder_spawn", "robot_spawn":
							e.Properties = json.RawMessage(`{}`)

						case "checkpoint":
							old, err := levels.DecodeEntityProps[levels.CheckpointProps](e)
							if err == nil {

								vp, err := volume_from(old.VolumeProps)
								if err == nil {

									save := parseYesNo(vals["save_state"])
									e.Properties, _ = json.Marshal(levels.CheckpointProps{VolumeProps: vp, SaveState: &save})

								} else {
									return err
								}

							} else {
								return err
							}

						case "exit", "level_exit":
							old, err := levels.DecodeEntityProps[levels.ExitProps](e)
							if err == nil {

								vp, err := volume_from(old.VolumeProps)
								if err == nil {
									e.Properties, _ = json.Marshal(levels.ExitProps{VolumeProps: vp, TargetLevel: vals["target_level"]})
								} else {
									return err
								}

							} else {
								return err
							}

						case "sublevel_door":
							old, err := levels.DecodeEntityProps[levels.SublevelDoorProps](e)
							if err == nil {

								vp, err := volume_from(old.VolumeProps)
								if err == nil {
									if vals["target_level"] == "" {
										return errors.New("sublevel door needs a target level")
									} else {
										e.Properties, _ = json.Marshal(levels.SublevelDoorProps{
											VolumeProps: vp, TargetLevel: vals["target_level"],
											TargetSpawn: vals["target_spawn"], ReturnSpawn: vals["return_spawn"],
										})
									}
								} else {
									return err
								}

							} else {
								return err
							}

						case "transport_door":
							old, err := levels.DecodeEntityProps[levels.TransportDoorProps](e)
							if err == nil {

								vp, err := volume_from(old.VolumeProps)
								if err == nil {

									tx, err := opt_float("target_x")
									if err == nil {

										ty, err := opt_float("target_y")
										if err == nil {

											tz, err := opt_float("target_z")
											if err == nil {

												try, err := opt_float("target_ry")
												if err == nil {

													ex, err := opt_float("exit_x")
													if err == nil {

														ey, err := opt_float("exit_y")
														if err == nil {

															ez, err := opt_float("exit_z")
															if err == nil {

																ery, err := opt_float("exit_ry")
																if err == nil {

																	count := 0
																	for _, p := range []*float32{tx, ty, tz} {
																		if p != nil {
																			count++
																		}
																	}
																	if (count != 0 && count != 3) == false {

																		ecount := 0
																		for _, p := range []*float32{ex, ey, ez} {
																			if p != nil {
																				ecount++
																			}
																		}
																		if (ecount != 0 && ecount != 3) == false {

																			cooldown, err := float_val("cooldown")
																			if (err != nil || cooldown < 0) == false {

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
																				if (props.Link == "" && props.TargetPosition == nil) == false {
																					e.Properties, _ = json.Marshal(props)
																				} else {
																					return errors.New("door needs a link or a one-way target position")
																				}

																			} else {
																				return errors.New("cooldown must be zero or positive")
																			}

																		} else {
																			return errors.New("exit position needs X, Y and Z (or leave all blank)")
																		}

																	} else {
																		return errors.New("target position needs X, Y and Z (or leave all blank)")
																	}

																} else {
																	return err
																}

															} else {
																return err
															}

														} else {
															return err
														}

													} else {
														return err
													}

												} else {
													return err
												}

											} else {
												return err
											}

										} else {
											return err
										}

									} else {
										return err
									}

								} else {
									return err
								}

							} else {
								return err
							}

						case "key_door":
							old, err := levels.DecodeEntityProps[levels.KeyDoorProps](e)
							if err == nil {

								vp, err := volume_from(old.VolumeProps)
								if err == nil {

									key := strings.ToLower(vals["key"])
									if levels.ValidKeyColor(key) == true {
										e.Properties, _ = json.Marshal(levels.KeyDoorProps{VolumeProps: vp, Key: key})
									} else {
										return errors.New("key must be A-H or yellow, red, green, blue, magenta, orange, brown, or cyan")
									}

								} else {
									return err
								}

							} else {
								return err
							}

						case "switch":
							old, err := levels.DecodeEntityProps[levels.SwitchProps](e)
							if err == nil {

								vp, err := volume_from(old.VolumeProps)
								if err == nil {

									cooldown, err := float_val("cooldown")
									if err != nil || cooldown < 0 {
										return errors.New("cooldown must be zero or positive")
									} else if vals["link"] == "" {
										return errors.New("switch needs a linked door or elevator")
									} else {
										e.Properties, _ = json.Marshal(levels.SwitchProps{
											VolumeProps: vp, Link: vals["link"], Cooldown: cooldown, Once: parseYesNo(vals["once"]),
										})
									}

								} else {
									return err
								}

							} else {
								return err
							}

						case "elevator":
							old, err := levels.DecodeEntityProps[levels.ElevatorProps](e)
							if err == nil {

								vp, err := volume_from(old.VolumeProps)
								if err == nil {

									tx, err := float_val("target_x")
									if err == nil {

										ty, err := float_val("target_y")
										if err == nil {

											tz, err := float_val("target_z")
											if err == nil {

												speed, err := float_val("speed")
												if (err != nil || speed < 0) == false {

													wait, err := float_val("wait")
													if (err != nil || wait < 0) == false {

														path := []levels.ElevatorWaypoint{{Position: levels.Vec3{tx, ty, tz}, Wait: wait}}
														if raw := strings.TrimSpace(vals["extra_path"]); raw != "" {
															for _, entry := range strings.Split(raw, ";") {

																parts := strings.Split(strings.TrimSpace(entry), ",")
																if len(parts) == 3 {

																	var xyz [3]float32
																	for i := range parts {

																		v, perr := strconv.ParseFloat(strings.TrimSpace(parts[i]), 32)
																		if perr == nil {
																			xyz[i] = float32(v)
																		} else {
																			return errors.New("extra waypoint has a non-numeric coordinate")
																		}

																	}
																	path = append(path, levels.ElevatorWaypoint{Position: levels.Vec3{xyz[0], xyz[1], xyz[2]}, Wait: wait})

																} else {
																	return errors.New("extra waypoints use X,Y,Z;X,Y,Z")
																}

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

													} else {
														return errors.New("wait must be zero or positive")
													}

												} else {
													return errors.New("speed must be zero or positive")
												}

											} else {
												return err
											}

										} else {
											return err
										}

									} else {
										return err
									}

								} else {
									return err
								}

							} else {
								return err
							}

						default:
							return fmt.Errorf("editor.editorState.ApplyProperties: Entity type %q has no editable properties", e.Type)

						}

						// Validate the whole level on a copy before committing.
						copy_level := *ed.level
						copy_entities := append([]levels.EntitySpec(nil), ed.level.Entities...)
						copy_entities[ed.selected] = e
						copy_level.Entities = copy_entities
						if err := copy_level.Validate(ed.lib.Resolver, ed.lib.Registry); err == nil {

							ed.pushUndo()
							ed.level.Entities[ed.selected] = e
							ed.dirty = true
							ed.status = "UPDATED " + e.ID
							return nil

						} else {
							return err
						}

					} else {
						return err
					}

				} else {
					return err
				}

			} else {
				return err
			}

		} else {
			return err
		}

	}

}

func (ed *editorState) drawOverlay(b *ui.Batch, w, h float32, vp maths.Mat4, palette []editorPaletteEntry) {

	forward := ed.cam.forward()
	preview_active := ed.modal == editorModalNone && ed.palette >= 0 && ed.palette < len(palette)
	var preview_pos maths.Vec3
	if preview_active == true {
		preview_pos = ed.snappedPlacement()
	}

	// Draw existing trigger volumes first so markers/labels sit on top.
	for i, e := range ed.level.Entities {
		if center, size, ok := entityTriggerBox(e); ok == true {

			meta := editorEntityMeta(e.Type)
			color := ui.RGBA(meta.Color.R, meta.Color.G, meta.Color.B, 0.42)
			if i == ed.selected {
				color = ui.RGBA(0.98, 0.72, 0.24, 0.85)
			}
			drawWireBox(b, vp, ed.cam.position, forward, w, h, center, size, color)

		}
	}

	half := levels.GridSize * 0.5
	cell_center := preview_pos.Add(maths.V3(half, half, half))

	// Highlight the hovered grid tile/block under the placement cursor.
	if preview_active == true {
		drawFilledBox(b, vp, ed.cam.position, forward, w, h, cell_center, maths.V3(levels.GridSize, levels.GridSize, levels.GridSize),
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
		if sx, sy, ok := projectWorld(vp, ed.cam.position, forward, center, w, h); ok == true {

			b.Rect(sx-4, sy-4, 8, 8, ui.RGBA(color.R, color.G, color.B, 0.45))
			b.Outline(sx-4, sy-4, 8, 8, 1.5, color)
			vis := "HIDDEN"
			if t.Light.Visible == true {
				vis = "VISIBLE"
			}
			b.Text(sx+8, sy-6, 1.25, fmt.Sprintf("%s %s", strings.ToUpper(t.Light.Type), vis), color)

		}

	}

	// Existing entity markers.
	for i, e := range ed.level.Entities {

		pos := e.Transform.Position.Vector()
		sx, sy, ok := projectWorld(vp, ed.cam.position, forward, pos, w, h)
		if ok == false {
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
	draw_guide := func(from, to maths.Vec3, color ui.Color, label_a, label_b string) {

		ax, ay, aok := projectWorld(vp, ed.cam.position, forward, from, w, h)
		bx, by, bok := projectWorld(vp, ed.cam.position, forward, to, w, h)
		if aok == false || bok == false {
			return
		}
		b.Line(ax, ay, bx, by, 2, color)
		b.Outline(bx-4, by-4, 8, 8, 1.5, color)
		if label_b != "" {
			b.Text(bx+7, by-6, 1.25, label_b, color)
		}
		_ = label_a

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
					draw_guide(prev, next, ui.RGBA(0.45, 0.86, 1.0, 0.9), "", fmt.Sprintf("%s WP%d", e.ID, i+1))
					prev = next

				}
			} else {
				draw_guide(prev, props.TargetPosition.Vector(), ui.RGBA(0.45, 0.86, 1.0, 0.9), "", e.ID+" WP1")
			}

		case "transport_door":
			props, err := levels.DecodeEntityProps[levels.TransportDoorProps](e)
			if err != nil {
				continue
			}
			door_pos := e.Transform.Position.Vector()
			if props.ExitPosition != nil {
				draw_guide(door_pos, props.ExitPosition.Vector(), ui.RGBA(0.80, 0.56, 1.0, 0.9), "", e.ID+" EXIT")
			}
			if props.TargetPosition != nil {
				draw_guide(door_pos, props.TargetPosition.Vector(), ui.RGBA(0.98, 0.64, 0.32, 0.9), "", e.ID+" TARGET")
			}

		}
	}

	// Ghost preview of the selected palette item at the hovered tile.
	if preview_active == true {

		entry := palette[ed.palette]
		meta := entry.Info
		color := meta.Color
		preview_center := preview_pos
		preview_size := meta.Footprint
		if entry.IsTile == true {

			preview_center = cell_center
			preview_size = maths.V3(levels.GridSize, levels.GridSize, levels.GridSize)

		}
		if preview_size.X > 0 || preview_size.Y > 0 || preview_size.Z > 0 {
			if entry.Variant != "" {

				yaw := ed.snappedTileYawDeg()
				if strings.HasPrefix(entry.Variant, "auto_") == true {

					tile := levels.IndexTileNeighbors(ed.level.Tiles).Resolve(levels.TileSpec{
						Variant: entry.Variant, Position: levels.Vec3{preview_pos.X, preview_pos.Y, preview_pos.Z},
						Rotation: levels.Euler{0, yaw, 0},
					})
					yaw = tile.Rotation[1]
					for _, candidate := range palette {
						if candidate.Variant == tile.Variant {

							entry = candidate
							break

						}
					}

				}
				if entry.Type == levels.TileRamp {
					yaw = -yaw
				}
				q := (levels.Euler{0, yaw, 0}).Quaternion()
				origin := preview_pos.Add(maths.V3(.5, 0, .5))
				drawVariant(b, entry.Mesh, color, .36, func(v maths.Vec3) (float32, float32, bool) {
					return projectWorld(vp, ed.cam.position, forward, origin.Add(q.Rotate(v)), w, h)
				})

			} else if entry.Type == levels.TileLight && entry.LightVisible == false {
				// Transparent light preview: outline only so it reads as a light source
				// with no rendered block.
				drawWireBox(b, vp, ed.cam.position, forward, w, h, preview_center, preview_size,
					ui.RGBA(color.R, color.G, color.B, 0.95))
			} else {

				face_alpha := float32(0.20)
				if entry.Type == levels.TileLight && entry.LightVisible {
					face_alpha = 0.38
				}
				drawFilledBox(b, vp, ed.cam.position, forward, w, h, preview_center, preview_size,
					ui.RGBA(color.R, color.G, color.B, face_alpha), ui.RGBA(color.R, color.G, color.B, 0.95))

			}
		}
		if sx, sy, ok := projectWorld(vp, ed.cam.position, forward, preview_center, w, h); ok == true {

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
	sidebar_x := editorSidebarRect(w, h).X
	top_w := float32(720)
	if limit := sidebar_x - 36; top_w > limit {
		top_w = limit
	}
	drawPanel(b, 18, 16, top_w, 78)
	dirty := ""
	if ed.dirty == true {
		dirty = " *UNSAVED*"
	}
	b.Text(32, 26, 2.3, fmt.Sprintf("EDITOR  %s  \"%s\"%s", ed.level.ID, ed.level.Name, dirty), ui.ColorWhite)
	pal_name := "NONE"
	if ed.palette >= 0 && ed.palette < len(palette) {
		pal_name = palette[ed.palette].Info.Display
	}
	b.Text(32, 56, 1.8, fmt.Sprintf("STYLE %s   PALETTE [%d] %s   GRID %.2fm (FIXED)   DIST %.1fm", ed.level.Style, ed.palette+1, pal_name, levels.GridSize, ed.placeDist), ui.ColorLine)

	// Right-hand palette/selection sidebar.
	ed.drawSidebar(b, w, h, palette)

	if ed.showHelp == true {

		lines := []string{
			"WASD FLY  MOUSE LOOK  Q/E DOWN/UP  SHIFT BOOST  WHEEL PLACE DIST  SHIFT+WHEEL PALETTE",
			"1-9 PALETTE  F/ENTER/LMB PLACE  TAB/[ ] SELECT  R PROPERTIES  C CLONE  DEL DELETE",
			"CTRL+S SAVE  CTRL+Z/Y UNDO/REDO  P PLAYTEST  ESC MENU  H HIDE HELP",
		}
		ph := float32(22 + len(lines)*22)
		help_w := float32(890)
		if limit := sidebar_x - 36; help_w > limit {
			help_w = limit
		}
		drawPanel(b, 18, h-ph-16, help_w, ph)
		for i, line := range lines {
			b.Text(30, h-ph+2+float32(i)*22, 1.55, line, ui.ColorDim)
		}

	}

	if ed.status != "" {

		msg_w := ui.TextWidth(ed.status, 1.9) + 36
		max_w := w - 390
		if msg_w > max_w {
			msg_w = max_w
		}
		cx := (sidebar_x - 18) * 0.5
		if cx < 120 {
			cx = w * 0.5
		}
		b.Rect(cx-msg_w*0.5, h-56, msg_w, 34, ui.RGBA(0.02, 0.03, 0.05, 0.82))
		b.Outline(cx-msg_w*0.5, h-56, msg_w, 34, 1, ui.RGBA(0.25, 0.36, 0.44, 0.8))
		b.TextCentered(cx, h-49, 1.9, ed.status, ui.ColorGold)

	}

}

func (ed *editorState) drawSidebar(b *ui.Batch, w, h float32, palette []editorPaletteEntry) {

	p := editorSidebarRect(w, h)
	drawPanel(b, p.X, p.Y, p.W, p.H)
	b.Text(p.X+16, p.Y+12, 2.1, "PALETTE / TILES", ui.ColorWhite)
	b.TextRight(p.X+p.W-14, p.Y+17, 1.2, "SHIFT+WHEEL", ui.ColorDim)
	rows_area := p.H - 42 - 185
	max_rows := int(rows_area / 29)
	if max_rows < 5 {
		max_rows = 5
	}
	if max_rows > len(palette) {
		max_rows = len(palette)
	}
	if ed.palette < ed.paletteScroll {
		ed.paletteScroll = ed.palette
	}
	if ed.palette >= ed.paletteScroll+max_rows {
		ed.paletteScroll = ed.palette - max_rows + 1
	}
	if ed.paletteScroll > len(palette)-max_rows {
		ed.paletteScroll = len(palette) - max_rows
	}
	if ed.paletteScroll < 0 {
		ed.paletteScroll = 0
	}
	y := p.Y + 42
	for n := 0; n < max_rows && ed.paletteScroll+n < len(palette); n++ {

		i := ed.paletteScroll + n
		entry := palette[i]
		selected := i == ed.palette
		row := Rect{X: p.X + 10, Y: y, W: p.W - 20, H: 27}
		if selected == true {

			b.Rect(row.X, row.Y, row.W, row.H, ui.RGBA(0.14, 0.32, 0.36, 0.95))
			b.Outline(row.X, row.Y, row.W, row.H, 1, ui.ColorLine)

		} else {

			b.Rect(row.X, row.Y, row.W, row.H, ui.RGBA(0.04, 0.06, 0.09, 0.85))
			b.Outline(row.X, row.Y, row.W, row.H, 1, ui.RGBA(0.18, 0.24, 0.30, 0.8))

		}
		meta := entry.Info
		if entry.Variant != "" {
			drawVariant(b, entry.Mesh, meta.Color, 1, func(v maths.Vec3) (float32, float32, bool) {
				return row.X + 15 + (v.X-v.Z)*11, row.Y + 20 - v.Y*14 + (v.X+v.Z)*5, true
			})
		} else {

			b.Rect(row.X+8, row.Y+6, 15, 15, ui.RGBA(meta.Color.R, meta.Color.G, meta.Color.B, 0.35))
			b.Outline(row.X+8, row.Y+6, 15, 15, 2, meta.Color)

		}
		name_color := ui.ColorWhite
		if selected == true {
			name_color = ui.ColorGold
		}
		prefix := "  "
		if i < 9 {
			prefix = fmt.Sprintf("%d ", i+1)
		}
		b.Text(row.X+29, row.Y+6, 1.45, prefix+meta.Display, name_color)
		b.TextRight(row.X+row.W-8, row.Y+7, 1.05, meta.Shape+" "+meta.SizeLabel, ui.ColorDim)
		y += 29

	}
	if len(palette) > max_rows {

		b.TextRight(p.X+p.W-14, y+2, 1.05, fmt.Sprintf("%d-%d / %d", ed.paletteScroll+1, ed.paletteScroll+max_rows, len(palette)), ui.ColorDim)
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
			if t.Light.Visible == true {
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
		if _, size, ok := entityTriggerBox(e); ok == true {

			b.Text(p.X+18, y, 1.25, fmt.Sprintf("VOL  %.0f x %.0f x %.0f", size.X, size.Y, size.Z), ui.ColorDim)
			y += 17

		}

	} else {

		b.Text(p.X+18, y, 1.3, "NONE", ui.ColorDim)
		y += 19
		b.Text(p.X+18, y, 1.15, "TAB / [ ] CYCLES OBJECTS", ui.ColorDim)
		y += 19

	}
	mode_text := strings.ToUpper(string(ed.level.EffectiveMode()))
	view_mode := "FIRST PERSON"
	if ed.level.View != nil && ed.level.View.Default == levels.ViewThirdPerson {
		view_mode = "THIRD PERSON"
	}
	objective_ids := make([]string, 0, len(ed.level.Objectives))
	for _, objective := range ed.level.Objectives {
		objective_ids = append(objective_ids, objective.ID)
	}
	objective_text := ""
	if len(objective_ids) > 0 {
		objective_text = "   OBJ " + strings.Join(objective_ids, ",")
	}
	b.Text(p.X+16, p.Y+p.H-22, 1.2, fmt.Sprintf("%d ENTITIES   %d TILES   %s / %s%s", len(ed.level.Entities), len(ed.level.Tiles), mode_text, view_mode, objective_text), ui.ColorDim)

}

func (ed *editorState) drawPauseModal(b *ui.Batch, w, h, mouse_x, mouse_y float32) {

	b.Rect(0, 0, w, h, gameui.Shade)
	pw, ph := float32(460), float32(340)
	px, py := w*0.5-pw*0.5, h*0.5-ph*0.5
	gameui.DrawPanel(b, px, py, pw, ph)
	gameui.DrawHeading(b, w*.5, py+22, 5, "EDITOR PAUSED")
	b.TextCentered(w*0.5, py+72, 2, "CTRL+S SAVES ANYTIME WHILE FLYING", gameui.Hint)
	labels := []string{"RESUME", "SAVE", "BACK TO LEVELS"}
	for i, label := range labels {

		r := editorPauseButtonRect(w, h, i)
		hovered := i == ed.pauseSel || r.contains(mouse_x, mouse_y)
		gameui.DrawButton(b, gameui.Rect(r), label, hovered, 3)

	}
	if ed.status != "" {
		b.TextCentered(w*0.5, py+ph-34, 2, b.FitLine(ed.status, 2, pw-32, false), gameui.Gold)
	}

}

func (ed *editorState) drawPropertiesModal(b *ui.Batch, w, h, mouse_x, mouse_y float32) {

	b.Rect(0, 0, w, h, gameui.Shade)
	n := len(ed.fields)
	panel := editorPropPanelRect(w, h, n)
	gameui.DrawPanel(b, panel.X, panel.Y, panel.W, panel.H)
	title := "ENTITY PROPERTIES"
	if ed.scriptEdit == true {
		title = fmt.Sprintf("LEVEL SCRIPTS (%d DEFINED)", len(ed.level.Scripts))
	} else if ed.objectiveEdit == true {
		title = fmt.Sprintf("LEVEL OBJECTIVES (%d DEFINED)", len(ed.level.Objectives))
	} else if ed.propertyTile && ed.selectedTile >= 0 && ed.selectedTile < len(ed.level.Tiles) {

		t := ed.level.Tiles[ed.selectedTile]
		title = fmt.Sprintf("TILE %s  (%s)", t.ID, t.Kind)

	} else if ed.selected >= 0 && ed.selected < len(ed.level.Entities) {

		e := ed.level.Entities[ed.selected]
		title = fmt.Sprintf("ENTITY %s  (%s)", e.ID, e.Type)

	}
	gameui.DrawHeading(b, w*.5, panel.Y+18, 3, b.FitLine(title, 3, panel.W-40, false))
	subtitle := "TAB/UP/DOWN FIELD   TYPE TO EDIT   ENTER APPLY   ESC CANCEL"
	if ed.scriptEdit == true {

		actions := strings.Join(scripting.ActionNames(), " ")
		conditions := strings.Join(scripting.ConditionNames(), " ")
		subtitle = "ACTIONS: " + actions + " | CONDITIONS: " + conditions

	} else if ed.objectiveEdit == true {
		subtitle = "OBJECTIVES ARE SHOWN IN THE HUD; SHARED OBJECTIVES COMPLETE FOR ALL CO-OP PLAYERS"
	}
	b.TextCentered(w*0.5, panel.Y+52, 1.5, b.FitLine(subtitle, 1.5, panel.W-32, false), gameui.Hint)
	rects := editorPropFieldRects(w, h, n)
	for i, f := range ed.fields {

		y := panel.Y + 78 + float32(i)*34
		label_color := ui.ColorWhite
		if i == ed.fieldActive {
			label_color = gameui.Gold
		}
		r := rects[i]
		b.Text(panel.X+28, y+6, 1.7, b.FitLine(f.Label, 1.7, r.X-panel.X-36, false), label_color)
		gameui.DrawInset(b, gameui.Rect(r), i == ed.fieldActive)
		shown := f.Value
		if i == ed.fieldActive && f.Kind != edFieldBool {
			shown += "_"
		}
		b.Text(r.X+10, r.Y+7, 2, b.FitLine(shown, 2, r.W-20, i == ed.fieldActive), ui.ColorWhite)

	}
	if ed.propError != "" {
		b.TextCentered(w*0.5, panel.Y+panel.H-80, 1.5, b.FitLine(ed.propError, 1.5, panel.W-32, false), gameui.Warning)
	}
	apply_r, cancel_r := editorPropButtonRects(w, h, n)
	gameui.DrawButton(b, gameui.Rect(apply_r), "APPLY", apply_r.contains(mouse_x, mouse_y), 2)
	gameui.DrawButton(b, gameui.Rect(cancel_r), "CANCEL", cancel_r.contains(mouse_x, mouse_y), 2)

}

func (ed *editorState) cyclePalette(dir int, palette []editorPaletteEntry) {

	if len(palette) == 0 {
		return
	}
	ed.palette = (ed.palette + dir + len(palette)) % len(palette)
	entry := palette[ed.palette]
	ed.status = "PALETTE [" + strconv.Itoa(ed.palette+1) + "] " + entry.Info.Display

}

// NewHarnessAdapter exposes the same tools and planner used by the Elder
// against this editor working copy. It is intended for the editing view, not
// while an in-process playtest session is authoritative.
func (ed *editorState) NewHarnessAdapter() (*editoradapter.Adapter, error) {

	bounds := gameharness.Box{
		Min: [3]float32{-10000, -1000, -10000},
		Max: [3]float32{10000, 10000, 10000},
	}
	policy := harness.Policy{
		Name: "editor-harness",
		AllowReadTools: []string{
			gameharness.ToolFindEntities, gameharness.ToolInspectEntity, gameharness.ToolFindPath,
		},
		AllowWriteKinds: []string{
			gameharness.OpPlaceTile, gameharness.OpCreateEntity, gameharness.OpSpawnItem,
			gameharness.OpSetStyle, gameharness.OpRemoveOwned,
		},
		MaxOperations: 64,
	}
	var resolver levels.AssetResolver
	if ed.lib != nil {
		resolver = ed.lib.Resolver
	}
	return editoradapter.New(editoradapter.Config{
		Document: ed, Principal: "editor", Policy: policy,
		Resolver:  resolver,
		Authority: gameharness.Authority{Region: &bounds},
		Styles:    []string{"arena", "keen1", "shared"},
	})

}

// HarnessBase returns the current editor working copy. The adapter treats it
// as the immutable base until a harness transaction commits.
func (ed *editorState) HarnessBase() *levels.Level {

	if ed == nil {
		return nil
	}
	return ed.level

}

// CommitHarness records one undo point and installs the validated effective
// level produced by the harness. It never runs while live playtest owns the
// world; callers must stop playtest or pause harness use first.
func (ed *editorState) CommitHarness(previous, next *levels.Level) error {

	if ed != nil && next != nil {

		ed.pushUndo()
		ed.level = next
		if ed.selected >= len(next.Entities) {
			ed.selected = len(next.Entities) - 1
		}
		if ed.selectedTile >= len(next.Tiles) {
			ed.selectedTile = len(next.Tiles) - 1
		}
		ed.dirty = true
		ed.sceneDirty = true
		return nil

	} else {
		return errors.New("editor.CommitHarness: nil level")
	}

}
