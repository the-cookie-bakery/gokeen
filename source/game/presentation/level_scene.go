package presentation

import "fmt"
import "gokeen/assets"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/render"
import "gokeen/engine/renderers/vulkan"
import "gokeen/levels"

// BuildLevelScene converts level geometry, tiles, environment, and lights into
// an engine-neutral render scene.
func BuildLevelScene(store *assets.Store, level *levels.Level) (render.Scene, error) {
	scene := render.Scene{
		Resources:        AssetResources{Store: store},
		FallbackMaterial: "shared/material/debug/default",
	}
	if fallback, ok := store.Pack().TileMaterial(level.Style, levels.TileFloor); ok == true {

		scene.FallbackMaterial = render.MaterialID(fallback)
	}

	for _, geometry := range level.Geometry {
		if geometry.Visible != nil && *geometry.Visible == false {

			continue
		}

		mesh, err := store.Mesh(assets.MeshID(geometry.Mesh))
		if err != nil {

			return render.Scene{}, err
		}

		appendMeshDraws(&scene, mesh, geometry.Transform.Transform().Matrix())
	}

	tile_visual, _, has_tiles, err := levels.BuildTileMeshes(level, store.Pack())
	if err != nil {

		return render.Scene{}, err
	}

	if has_tiles == true {

		appendMeshDraws(&scene, tile_visual, maths.M4Identity())
	}

	ambient := level.Environment.Ambient
	scene.Environment.Ambient = [3]float32{ambient[0], ambient[1], ambient[2]}
	if level.Environment.Sun != nil {

		scene.Environment.Sun = &render.Sun{
			Direction: level.Environment.Sun.Direction.Vector(),
			Color:     [3]float32{level.Environment.Sun.Color[0], level.Environment.Sun.Color[1], level.Environment.Sun.Color[2]},
			Intensity: level.Environment.Sun.Intensity,
		}
	}

	if level.Environment.Fog != nil {

		scene.Environment.Fog = &render.Fog{
			Color: [3]float32{level.Environment.Fog.Color[0], level.Environment.Fog.Color[1], level.Environment.Fog.Color[2]},
			Start: level.Environment.Fog.Start,
			End:   level.Environment.Fog.End,
		}
	}

	for _, spec := range level.Lights {
		position := spec.Transform.Position.Vector()
		direction := spec.Transform.Rotation.Quaternion().Rotate(maths.V3(0, 0, -1))
		if direction.LengthSquared() < 1e-6 {

			direction = maths.V3(0, -1, 0)
		}

		direction = direction.Normalize()
		color := [3]float32{spec.Color[0], spec.Color[1], spec.Color[2]}
		radius := spec.Range
		if radius <= 0 {

			radius = 18
		}

		light_type := render.LightType("")
		switch spec.Type {
		case levels.LightPoint:
			light_type = render.LightPoint
		case levels.LightSpot:
			light_type = render.LightSpot
		default:
			continue
		}

		scene.Lights = append(scene.Lights, render.Light{
			Type: light_type, Position: position, Direction: direction,
			Color: color, Intensity: spec.Intensity, Range: radius,
			InnerCone: spec.InnerCone, OuterCone: spec.OuterCone,
		})
	}

	for _, source := range levels.TileLightSources(level) {
		scene.Lights = append(scene.Lights, render.Light{
			Type:      render.LightPoint,
			Position:  source.Position,
			Color:     [3]float32{source.Light.Color[0], source.Light.Color[1], source.Light.Color[2]},
			Intensity: source.Light.Intensity,
			Range:     source.Light.Range,
		})
	}

	return scene, nil
}

// appendMeshDraws adds one mesh instance's submeshes to the scene draw list.
func appendMeshDraws(scene *render.Scene, mesh assets.Mesh, model maths.Mat4) {
	for _, submesh := range mesh.Submeshes {
		if submesh.IndexCount == 0 {

			continue
		}

		scene.Draws = append(scene.Draws, render.Draw{
			Mesh:       render.MeshID(mesh.ID),
			Material:   render.MaterialID(submesh.Material),
			IndexStart: submesh.IndexStart,
			IndexCount: submesh.IndexCount,
			Model:      model,
		})
	}
}

// UploadLevelScene builds and uploads a level render scene.
func UploadLevelScene(renderer *vulkan.Renderer, store *assets.Store, level *levels.Level) error {
	scene, err := BuildLevelScene(store, level)
	if err != nil {

		return fmt.Errorf("PRESENTATION: build level scene: %w", err)
	}

	return renderer.UploadScene(scene)
}

// AddMeshInstance uploads a mesh asset instance through the render adapter.
func AddMeshInstance(renderer *vulkan.Renderer, store *assets.Store, mesh_id assets.MeshID) (*vulkan.MeshInstance, error) {
	return renderer.AddMeshInstance(AssetResources{Store: store}, render.MeshID(mesh_id))
}
