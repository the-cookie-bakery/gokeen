package levels

import maths "gokeen/engine/mathematics"
import "encoding/json"
import "fmt"

type Vec3 [3]float32

func (v Vec3) Vector() maths.Vec3 {
	return maths.V3(v[0], v[1], v[2])
}

func (v Vec3) IsFinite() bool {
	return v.Vector().IsFinite()
}

func (v *Vec3) UnmarshalJSON(data []byte) error {

	var raw []float32
	if err := json.Unmarshal(data, &raw); err == nil {
		if len(raw) != 3 {
			return fmt.Errorf("levels.Vec3.UnmarshalJSON: Expected 3 components, got %d", len(raw))
		} else {

			*v = Vec3{raw[0], raw[1], raw[2]}
			return nil

		}
	} else {
		return fmt.Errorf("levels.Vec3.UnmarshalJSON: Expected [x, y, z]: %w", err)
	}

}

func (v Vec3) MarshalJSON() ([]byte, error) {
	return json.Marshal([]float32{v[0], v[1], v[2]})
}
