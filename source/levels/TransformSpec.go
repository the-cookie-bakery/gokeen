package levels

import maths "gokeen/engine/mathematics"

type TransformSpec struct {
	Position Vec3  `json:"position"`
	Rotation Euler `json:"rotation"`
	Scale    *Vec3 `json:"scale,omitempty"`
}

func (t TransformSpec) ScaleOrOne() maths.Vec3 {

	if t.Scale != nil {
		return t.Scale.Vector()
	} else {
		return maths.V3(1, 1, 1)
	}

}

func (t TransformSpec) Transform() maths.Transform {
	return maths.Transform{
		Position: t.Position.Vector(),
		Rotation: t.Rotation.Quaternion(),
		Scale:    t.ScaleOrOne(),
	}
}

func (t TransformSpec) IsFinite() bool {

	if t.Position.IsFinite() == false || t.Rotation.IsFinite() == false {
		return false
	} else if t.Scale != nil && t.Scale.IsFinite() == false {
		return false
	} else {
		return true
	}

}
