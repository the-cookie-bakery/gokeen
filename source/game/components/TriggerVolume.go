package components

import maths "gokeen/engine/mathematics"

// TriggerVolume is a gameplay trigger box or sphere attached to an entity.
type TriggerVolume struct {
	Center maths.Vec3
	Size   maths.Vec3
	Radius float32
	Entity string
}

// Contains reports whether point lies inside the trigger volume.
func (v TriggerVolume) Contains(point maths.Vec3) bool {

	if v.Radius <= 0 {

		half := v.Size.Scale(0.5)
		return point.X >= v.Center.X-half.X && point.X <= v.Center.X+half.X &&
			point.Y >= v.Center.Y-half.Y && point.Y <= v.Center.Y+half.Y &&
			point.Z >= v.Center.Z-half.Z && point.Z <= v.Center.Z+half.Z

	} else {
		return point.Distance(v.Center) <= v.Radius
	}

}
