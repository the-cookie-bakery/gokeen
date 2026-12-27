package editor

import (
	"sort"
	"strconv"

	"gokeen/assets"
	maths "gokeen/engine/mathematics"
	"gokeen/engine/ui"
	"gokeen/levels"
)

// editorPaletteEntry is one selectable item in the editor sidebar: either a
// gameplay entity or a grid building tile.
type editorPaletteEntry struct {
	Key          string
	Type         string
	IsTile       bool
	LightType    string
	LightVisible bool
	Info         editorEntityInfo
}

type editorEntityInfo struct {
	Display string
	// Shape is the coarse silhouette/category used for sorting and labels.
	Shape string
	// SizeLabel is the human-readable footprint/size shown in the sidebar.
	SizeLabel string
	// Footprint is the ghost preview box size in grid units/metres. A zero
	// component means that axis is drawn as a point marker rather than a box.
	Footprint maths.Vec3
	Color     ui.Color
	// SortVolume is the numeric footprint volume; kept explicit so sorting by
	// size stays stable even for point-like markers.
	SortVolume float32
}

func editorEntityMeta(typeName string) editorEntityInfo {
	switch typeName {
	case "keen_spawn":
		return editorEntityInfo{
			Display: "KEEN SPAWN", Shape: "CAPSULE", SizeLabel: "1X2X1",
			Footprint: maths.V3(1, 2, 1), Color: ui.RGB(0.38, 0.88, 0.55), SortVolume: 2,
		}
	case "yorp_spawn":
		return editorEntityInfo{
			Display: "YORP SPAWN", Shape: "POINT", SizeLabel: "1X1X1",
			Footprint: maths.V3(1, 1, 1), Color: ui.RGB(0.95, 0.45, 0.30), SortVolume: 1,
		}
	case "garg_spawn":
		return editorEntityInfo{
			Display: "GARG SPAWN", Shape: "POINT", SizeLabel: "1X1X1",
			Footprint: maths.V3(1, 1, 1), Color: ui.RGB(0.86, 0.24, 0.44), SortVolume: 1,
		}
	case "vorticon_spawn":
		return editorEntityInfo{
			Display: "VORTICON SPAWN", Shape: "POINT", SizeLabel: "1X1X1",
			Footprint: maths.V3(1, 1, 1), Color: ui.RGB(0.28, 0.58, 0.95), SortVolume: 1,
		}
	case "checkpoint":
		return editorEntityInfo{
			Display: "CHECKPOINT", Shape: "ZONE", SizeLabel: "2X3X2",
			Footprint: maths.V3(2, 3, 2), Color: ui.RGB(0.36, 0.68, 0.98), SortVolume: 12,
		}
	case "level_exit", "exit":
		return editorEntityInfo{
			Display: "LEVEL EXIT", Shape: "DOOR", SizeLabel: "2X3X2",
			Footprint: maths.V3(2, 3, 2), Color: ui.RGB(0.98, 0.72, 0.24), SortVolume: 12,
		}
	case "sublevel_door":
		return editorEntityInfo{
			Display: "SUBLEVEL DOOR", Shape: "DOOR", SizeLabel: "2X3X2",
			Footprint: maths.V3(2, 3, 2), Color: ui.RGB(0.98, 0.56, 0.22), SortVolume: 12,
		}
	case "transport_door":
		return editorEntityInfo{
			Display: "TRANSPORT DOOR", Shape: "DOOR", SizeLabel: "2X3X2",
			Footprint: maths.V3(2, 3, 2), Color: ui.RGB(0.78, 0.44, 0.98), SortVolume: 12,
		}
	case "key_door":
		return editorEntityInfo{
			Display: "KEY DOOR", Shape: "DOOR", SizeLabel: "1X3X1",
			Footprint: maths.V3(1, 3, 1), Color: ui.RGB(0.98, 0.86, 0.28), SortVolume: 3,
		}
	case "switch":
		return editorEntityInfo{
			Display: "SWITCH", Shape: "ZONE", SizeLabel: "1X2X1",
			Footprint: maths.V3(1, 2, 1), Color: ui.RGB(0.42, 0.96, 0.72), SortVolume: 2,
		}
	case "elevator":
		return editorEntityInfo{
			Display: "ELEVATOR", Shape: "TILE", SizeLabel: "2X1X2",
			Footprint: maths.V3(2, 1, 2), Color: ui.RGB(0.62, 0.72, 0.96), SortVolume: 4,
		}
	case levels.TileFloor:
		return editorEntityInfo{
			Display: "FLOOR TILE", Shape: "TILE", SizeLabel: "1X1X1",
			Footprint: maths.V3(1, 1, 1), Color: ui.RGB(0.42, 0.62, 0.78), SortVolume: 1,
		}
	case levels.TileWall:
		return editorEntityInfo{
			Display: "WALL TILE", Shape: "TILE", SizeLabel: "1X1X1",
			Footprint: maths.V3(1, 1, 1), Color: ui.RGB(0.76, 0.42, 0.38), SortVolume: 1,
		}
	case levels.TileRamp:
		return editorEntityInfo{
			Display: "RAMP TILE", Shape: "RAMP", SizeLabel: "1X1X1",
			Footprint: maths.V3(1, 1, 1), Color: ui.RGB(0.28, 0.72, 0.66), SortVolume: 1,
		}
	case levels.TileCover:
		return editorEntityInfo{
			Display: "COVER TILE", Shape: "TILE", SizeLabel: "1X1X1",
			Footprint: maths.V3(1, 1, 1), Color: ui.RGB(0.86, 0.62, 0.22), SortVolume: 1,
		}
	case levels.TileTunnel:
		return editorEntityInfo{
			Display: "TUNNEL TILE", Shape: "TILE", SizeLabel: "1X1X1",
			Footprint: maths.V3(1, 1, 1), Color: ui.RGB(0.58, 0.42, 0.86), SortVolume: 1,
		}
	case levels.TileHigh:
		return editorEntityInfo{
			Display: "HIGH TILE", Shape: "TILE", SizeLabel: "1X1X1",
			Footprint: maths.V3(1, 1, 1), Color: ui.RGB(0.66, 0.52, 0.32), SortVolume: 1,
		}
	case levels.TileHazard:
		return editorEntityInfo{
			Display: "HAZARD TILE", Shape: "TRIGGER", SizeLabel: "1X1X1",
			Footprint: maths.V3(1, 1, 1), Color: ui.RGB(0.96, 0.22, 0.18), SortVolume: 1,
		}
	case levels.TilePlatform:
		return editorEntityInfo{
			Display: "PLATFORM TILE", Shape: "PLATFORM", SizeLabel: "1XxX1",
			Footprint: maths.V3(1, 1, 1), Color: ui.RGB(0.48, 0.84, 0.72), SortVolume: 1,
		}
	case levels.TilePole:
		return editorEntityInfo{
			Display: "POLE TILE", Shape: "POLE", SizeLabel: "1X1X1",
			Footprint: maths.V3(1, 1, 1), Color: ui.RGB(0.88, 0.88, 0.94), SortVolume: 1,
		}
	default:
		return editorEntityInfo{
			Display: typeName, Shape: "ENTITY", SizeLabel: "?",
			Color: ui.ColorWhite,
		}
	}
}

func editorLightMeta(lightType string, visible bool) editorEntityInfo {
	name := "WARM"
	col := ui.RGB(1.0, 0.82, 0.52)
	switch lightType {
	case levels.LightCool:
		name = "COOL"
		col = ui.RGB(0.36, 0.86, 1.0)
	case levels.LightAlien:
		name = "ALIEN"
		col = ui.RGB(0.72, 0.40, 1.0)
	}
	display := name + " LIGHT (HIDDEN)"
	shape := "LIGHT"
	if visible {
		display = name + " LIGHT (VISIBLE)"
		shape = "LAMP"
	}
	return editorEntityInfo{
		Display: display, Shape: shape, SizeLabel: "1X1X1",
		Footprint: maths.V3(1, 1, 1), Color: col, SortVolume: 1,
	}
}

func editorTileMeta(t levels.TileSpec) editorEntityInfo {
	if t.Kind == levels.TileLight && t.Light != nil {
		return editorLightMeta(t.Light.Type, t.Light.Visible)
	}
	return editorEntityMeta(t.Kind)
}

// editorPalette returns placeable entity types, solid building tiles, and
// transparent/visible light variants available through the level's style
// fallback chain, sorted by size, then shape, then color, then display name.
func editorPalette(pack *assets.Pack, styleID string) []editorPaletteEntry {
	return editorPaletteWithMode(pack, styleID, "")
}

// editorPaletteForMode filters palette entries by mode-specific categories.
func editorPaletteForMode(pack *assets.Pack, styleID string, mode levels.Mode) []editorPaletteEntry {
	return editorPaletteWithMode(pack, styleID, mode)
}

// editorPaletteEntryAllowed reports whether an entity/tile fits a level mode.
func editorPaletteEntryAllowed(entry editorPaletteEntry, mode levels.Mode) bool {
	if mode == "" {
		return true
	}
	if entry.IsTile == true {
		return true
	}
	switch entry.Type {
	case "checkpoint", "sublevel_door":
		return mode == levels.ModeCoop || mode == levels.ModeCampaign
	case "yorp_spawn", "garg_spawn", "vorticon_spawn":
		return mode != levels.ModeCampaign || true
	default:
		return true
	}
}

func editorPaletteWithMode(pack *assets.Pack, styleID string, mode levels.Mode) []editorPaletteEntry {
	defs := levels.BuiltinEntityTypes()
	out := make([]editorPaletteEntry, 0, len(defs)+len(levels.TileKinds())+6)
	for _, def := range defs {
		out = append(out, editorPaletteEntry{Key: def.Type, Type: def.Type, Info: editorEntityMeta(def.Type)})
	}
	for _, kind := range levels.TileKinds() {
		if kind == levels.TileLight {
			continue
		}
		if pack != nil {
			if _, ok := pack.TileMaterial(styleID, kind); !ok {
				continue
			}
		}
		out = append(out, editorPaletteEntry{Key: kind, Type: kind, IsTile: true, Info: editorEntityMeta(kind)})
	}
	for _, lightType := range []string{levels.LightWarm, levels.LightCool, levels.LightAlien} {
		if pack != nil && !pack.HasLightType(styleID, lightType) {
			continue
		}
		for _, visible := range []bool{false, true} {
			key := "light_" + lightType + "_hidden"
			if visible {
				key = "light_" + lightType + "_visible"
			}
			out = append(out, editorPaletteEntry{
				Key: key, Type: levels.TileLight, IsTile: true,
				LightType: lightType, LightVisible: visible,
				Info: editorLightMeta(lightType, visible),
			})
		}
	}
	filtered := out[:0]
	for _, entry := range out {
		if editorPaletteEntryAllowed(entry, mode) == true {
			filtered = append(filtered, entry)
		}
	}
	out = filtered
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i].Info, out[j].Info
		if a.SortVolume != b.SortVolume {
			return a.SortVolume < b.SortVolume
		}
		if a.Shape != b.Shape {
			return a.Shape < b.Shape
		}
		if a.Color.R != b.Color.R {
			return a.Color.R < b.Color.R
		}
		if a.Color.G != b.Color.G {
			return a.Color.G < b.Color.G
		}
		if a.Color.B != b.Color.B {
			return a.Color.B < b.Color.B
		}
		return a.Display < b.Display
	})
	return out
}

func (ed *editorState) cyclePalette(dir int, palette []editorPaletteEntry) {
	if len(palette) == 0 {
		return
	}
	ed.palette = (ed.palette + dir + len(palette)) % len(palette)
	entry := palette[ed.palette]
	ed.status = "PALETTE [" + strconv.Itoa(ed.palette+1) + "] " + entry.Info.Display
}
