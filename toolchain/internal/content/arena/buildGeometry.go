package arena

import "gokeen/levels"

func buildGeometry() []levels.GeometryInstance {

	out := make([]levels.GeometryInstance, 0, len(visualAssets)+1)
	for _, def := range visualAssets {
		out = append(out, levels.GeometryInstance{
			ID:        def.Name,
			Mesh:      string(def.MeshID),
			Transform: levels.TransformSpec{Position: levels.Vec3{}, Rotation: levels.Euler{}},
			Visible:   boolPtr(true),
		})
	}
	out = append(out, levels.GeometryInstance{
		ID:        "collision",
		Mesh:      string(CollisionMesh),
		Transform: levels.TransformSpec{Position: levels.Vec3{}, Rotation: levels.Euler{}},
		Visible:   boolPtr(false),
	})
	return out

}
