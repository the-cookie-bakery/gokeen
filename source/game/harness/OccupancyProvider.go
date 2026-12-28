package gameharness

// OccupancyProvider returns the actors currently present in the live world.
type OccupancyProvider func() []ActorView
