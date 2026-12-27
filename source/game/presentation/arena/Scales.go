package arena

import "gokeen/assets"

// Scales stores model scales and vertical offsets derived from mesh bounds.
type Scales struct {
	RobotScale, RobotOffset float32
	YorpScale               float32
	YorpOffsetY             float32
	GargScale               float32
	GargOffsetY             float32
	VorticonScale           float32
	VorticonOffset          float32
	KeenScale               float32
	KeenOffsetY             float32
}

// NewScales derives visual scale/offset values from the asset pack.
func NewScales(store *assets.Store) Scales {

	var s Scales
	if store != nil {

		set := func(meshID assets.MeshID, target float32) (float32, float32) {

			mesh, err := store.Mesh(meshID)
			if (err != nil || mesh.Bounds.Max.Y <= mesh.Bounds.Min.Y) == false {

				scale := target / (mesh.Bounds.Max.Y - mesh.Bounds.Min.Y)
				return scale, -mesh.Bounds.Min.Y * scale

			} else {
				return 1, 0
			}

		}
		s.RobotScale, s.RobotOffset = set("shared/mesh/enemy/robot", 2.2)
		s.YorpScale, s.YorpOffsetY = set("shared/mesh/enemy/yorp", 2.0)
		s.GargScale, s.GargOffsetY = set("shared/mesh/enemy/garg", 2.9)
		// All four Vorticons share the same rig, sole plane and ear height.
		s.VorticonScale, s.VorticonOffset = set("shared/mesh/enemy/vorticon_guard", 2.4)
		mesh, err := store.Mesh("shared/mesh/character/keen_skinned")
		if err == nil {

			s.KeenScale = PlayerModelScale
			s.KeenOffsetY = -mesh.Bounds.Min.Y * s.KeenScale

		} else {
			s.KeenScale = PlayerModelScale
		}
		return s

	} else {
		return s
	}

}
