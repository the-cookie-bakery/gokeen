package arena

import "fmt"
import "gokeen/assets"

// AddToPack builds the procedural arena layout on top of an existing pack.
// Raw authored block/prop assets are compiled before this step; procedural
// visual fallbacks are only generated when a corresponding raw asset is
// absent. This keeps the arena layout (collision mesh, style materials, and
// level document) deterministic while the editable geometry lives in .blend
// files under assets/.
func AddToPack(p *assets.Pack) error {

	if p != nil {
		// Drop the former combined visual mesh when regenerating.
		delete(p.Meshes, assets.MeshID("arena/mesh/level/visual"))
		// Ensure style materials and procedural fallback textures exist. Existing
		// rawasset materials with the same runtime IDs are preserved.
		for _, def := range []struct {
			id   assets.TextureID
			name string
			kind string
		}{
			{TextureGrid, "arena grid", "grid"},
			{"arena/texture/tile/panel", "arena panel", "panel"},
			{"arena/texture/tile/hazard", "arena hazard stripes", "hazard"},
			{"arena/texture/tile/ribs", "arena ribs", "ribs"},
			{"arena/texture/tile/plain", "arena plain metal", "plain"},
		} {

			if _, exists := p.Textures[def.id]; exists == true {
				continue
			}
			// Only materialize fallback textures when a material actually needs them.
			needed := false
			for _, spec := range materialSpecs {

				tex := spec.texture
				if tex == "" {
					tex = TextureGrid
				}
				if tex != def.id {
					continue
				}
				if _, exists := p.Materials[MaterialID(spec.slot)]; exists == false {
					needed = true
				}

			}
			if needed == false {
				continue
			}
			p.Textures[def.id] = assets.Texture{
				ID: def.id, Name: def.name, Width: 64, Height: 64,
				Format: assets.TextureFormatRGBA8, Data: arenaTexturePixels(64, def.kind),
			}

		}
		for _, spec := range materialSpecs {

			if _, exists := p.Materials[MaterialID(spec.slot)]; exists == true {
				continue
			}
			tex := spec.texture
			if tex == "" {
				tex = TextureGrid
			}
			p.Materials[MaterialID(spec.slot)] = assets.Material{
				ID: MaterialID(spec.slot), Name: "arena " + string(spec.slot),
				BaseColor: spec.color, Specular: spec.spec, Shininess: spec.shine,
				Emissive: spec.emissive,
				Layers:   []assets.MaterialLayer{{Texture: tex, UVSet: 0, Blend: assets.BlendReplace}},
			}

		}
		visual_builders := make(map[string]*meshBuilder, len(visualAssets))
		for _, def := range visualAssets {

			if _, exists := p.Meshes[def.MeshID]; exists == true {
				continue
			}
			visual_builders[def.Name] = newMeshBuilder()

		}
		collision_builder := newMeshBuilder()
		for _, prim := range BuildWorld() {

			add_to := func(b *meshBuilder) {
				if prim.kind == "box" {
					b.addBox(prim.slot, prim.min, prim.max)
				} else {
					b.addRamp(prim.slot, prim.min, prim.max, prim.high)
				}
			}
			name := visualAssetName(prim)
			if builder, ok := visual_builders[name]; ok == true {
				add_to(builder)
			}
			if prim.visualOnly == false {
				add_to(collision_builder)
			}

		}
		for _, def := range visualAssets {

			builder, ok := visual_builders[def.Name]
			if ok == false {
				continue
			}
			mesh, has_geometry, err := buildSlotMesh(builder, def.slot, def.MeshID, "arena "+def.Name)
			if err == nil {
				if has_geometry == false {
					return fmt.Errorf("arena.AddToPack: Arena visual asset %q has no geometry", def.Name)
				} else {
					p.Meshes[def.MeshID] = mesh
				}
			} else {
				return err
			}

		}
		collision, err := buildCollisionMesh(collision_builder, CollisionMesh)
		if err == nil {

			p.Meshes[CollisionMesh] = collision
			return nil

		} else {
			return err
		}

	} else {
		return fmt.Errorf("arena.AddToPack: Nil pack")
	}

}
