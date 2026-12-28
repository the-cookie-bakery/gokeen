package gameharness

// The planner uses the same tile-grid collision convention as authored levels:
// a solid tile at integer cell (x,y,z) occupies [x,x+1] x [y,y+1] x [z,z+1].
// Feet positions are integer ground heights. Jump edges cover ordinary Keen
// run-up jumps without a pogo stick. Geometry instances are rejected because a
// tile-only planner must not claim routes through arbitrary collision meshes.

const (
	maxJumpReach = 3 // cells horizontally, run-up jump without pogo
	maxJumpRise  = 1 // feet may land at most one metre above takeoff
	maxDrop      = 3 // conservative drop depth represented by an edge
)
