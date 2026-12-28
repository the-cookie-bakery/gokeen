package testdriver

import "gokeen/harness"

// Config configures a deterministic caller. Anchor is a walkable feet position
// used as the centre for random attempts. Radius is the horizontal cell range.
type Config struct {
	Service   *harness.Service
	Principal harness.Principal
	Seed      int64
	Stress    bool
	Anchor    [3]int
	Radius    int
	Target    [3]int
}
