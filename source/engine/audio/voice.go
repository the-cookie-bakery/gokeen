package audio

type voice struct {
	id       uint64
	clip     *clipData
	cursor   float64
	step     float64
	gain     float32
	pan      float32
	loop     bool
	priority int
	bus      Bus
	tag      string
}
