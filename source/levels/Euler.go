package levels

import maths "gokeen/engine/mathematics"
import "encoding/json"
import "fmt"

// Euler stores rotation in degrees around X, Y, and Z.
type Euler [3]float32

func (e Euler) Quaternion() maths.Quat {
	return maths.QFromEulerDegrees(e[0], e[1], e[2])
}

func (e Euler) IsFinite() bool {
	return finite32(e[0]) && finite32(e[1]) && finite32(e[2])
}

func (e *Euler) UnmarshalJSON(data []byte) error {

	var raw []float32
	if err := json.Unmarshal(data, &raw); err == nil {
		if len(raw) != 3 {
			return fmt.Errorf("levels.Euler.UnmarshalJSON: Expected 3 components, got %d", len(raw))
		} else {

			*e = Euler{raw[0], raw[1], raw[2]}
			return nil

		}
	} else {
		return fmt.Errorf("levels.Euler.UnmarshalJSON: Expected [pitch, yaw, roll] degrees: %w", err)
	}

}

func (e Euler) MarshalJSON() ([]byte, error) {
	return json.Marshal([]float32{e[0], e[1], e[2]})
}
