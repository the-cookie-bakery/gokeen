package editor

import "gokeen/assets"
import "gokeen/levels"
import "sort"
import "strings"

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
			if _, ok := pack.TileMaterial(styleID, kind); ok == false {
				continue
			}
		}
		out = append(out, editorPaletteEntry{Key: kind, Type: kind, IsTile: true, Info: editorEntityMeta(kind)})

	}
	if pack != nil {
		for name, variant := range pack.Styles[assets.StyleID(styleID)].Variants {

			mesh, ok := pack.Meshes[variant.Mesh]
			if ok == false {
				continue
			}
			info := editorTileMeta(levels.TileSpec{Kind: variant.Kind, Variant: name})
			info.Shape = strings.ToUpper(variant.Group)
			info.Footprint = mesh.Bounds.Max.Sub(mesh.Bounds.Min)
			out = append(out, editorPaletteEntry{
				Key: "variant_" + name, Type: variant.Kind, Variant: name,
				IsTile: true, Info: info, Mesh: mesh,
			})

		}
	}
	for _, light_type := range []string{levels.LightWarm, levels.LightCool, levels.LightAlien} {

		if pack != nil && pack.HasLightType(styleID, light_type) == false {
			continue
		}
		for _, visible := range []bool{false, true} {

			key := "light_" + light_type + "_hidden"
			if visible == true {
				key = "light_" + light_type + "_visible"
			}
			out = append(out, editorPaletteEntry{
				Key: key, Type: levels.TileLight, IsTile: true,
				LightType: light_type, LightVisible: visible,
				Info: editorLightMeta(light_type, visible),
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
		if out[i].Variant != "" || out[j].Variant != "" {
			if out[i].Variant == "" || out[j].Variant == "" {
				return out[i].Variant == ""
			} else if a.Shape != b.Shape {
				return a.Shape < b.Shape
			} else {
				return a.Display < b.Display
			}
		} else if a.SortVolume != b.SortVolume {
			return a.SortVolume < b.SortVolume
		} else if a.Shape != b.Shape {
			return a.Shape < b.Shape
		} else if a.Color.R != b.Color.R {
			return a.Color.R < b.Color.R
		} else if a.Color.G != b.Color.G {
			return a.Color.G < b.Color.G
		} else if a.Color.B != b.Color.B {
			return a.Color.B < b.Color.B
		} else {
			return a.Display < b.Display
		}

	})
	return out

}
