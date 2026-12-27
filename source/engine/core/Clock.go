package core

type Clock struct {
	TickRate      int
	FixedDelta    float64
	MaxFrameDelta float64
	accumulator   float64
	totalTime     float64
}

func NewClock(tick_rate int) *Clock {

	if tick_rate <= 0 {
		tick_rate = DefaultTickRate
	}
	return &Clock{
		TickRate:      tick_rate,
		FixedDelta:    1 / float64(tick_rate),
		MaxFrameDelta: DefaultMaxFrame,
	}

}

// Advance consumes a frame delta and returns the number of fixed steps to run
// and the interpolation alpha for rendering.
func (c *Clock) Advance(delta float64) (steps int, alpha float32) {

	if delta < 0 {
		delta = 0
	}
	if delta > c.MaxFrameDelta {
		delta = c.MaxFrameDelta
	}
	c.accumulator += delta
	c.totalTime += delta
	for c.accumulator >= c.FixedDelta {

		c.accumulator -= c.FixedDelta
		steps++

	}
	alpha = float32(c.accumulator / c.FixedDelta)
	return steps, alpha

}

func (c *Clock) TotalTime() float64 {
	return c.totalTime
}

func (c *Clock) Reset() {

	c.accumulator = 0
	c.totalTime = 0

}

const (
	DefaultTickRate = 120
	DefaultMaxFrame = 0.25
)
