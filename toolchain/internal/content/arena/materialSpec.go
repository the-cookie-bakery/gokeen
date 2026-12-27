package arena

import "gokeen/assets"

type materialSpec struct {
	slot     Slot
	color    [4]float32
	spec     [3]float32
	shine    float32
	tile     int
	emissive [3]float32
	texture  assets.TextureID
}
