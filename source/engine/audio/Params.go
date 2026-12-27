package audio

import maths "gokeen/engine/mathematics"

type Params struct {
	Volume      float32
	Pitch       float32
	Pan         float32
	Loop        bool
	Priority    int
	Bus         Bus
	Spatial     bool
	Position    maths.Vec3
	MaxDistance float32
	Tag         string
	MinInterval float32
}
