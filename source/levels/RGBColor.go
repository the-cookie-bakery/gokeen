package levels

import "encoding/json"
import "fmt"

type RGBColor [3]float32

func (c RGBColor) IsFinite() bool {
	return finite32(c[0]) && finite32(c[1]) && finite32(c[2])
}

func (c *RGBColor) UnmarshalJSON(data []byte) error {

	var raw []float32
	if err := json.Unmarshal(data, &raw); err == nil {
		if len(raw) != 3 {
			return fmt.Errorf("levels.RGB.UnmarshalJSON: Expected 3 components, got %d", len(raw))
		} else {

			*c = RGBColor{raw[0], raw[1], raw[2]}
			return nil

		}
	} else {
		return fmt.Errorf("levels.RGB.UnmarshalJSON: Expected [r, g, b]: %w", err)
	}

}

func (c RGBColor) MarshalJSON() ([]byte, error) {
	return json.Marshal([]float32{c[0], c[1], c[2]})
}
