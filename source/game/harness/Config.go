package gameharness

import "gokeen/levels"

// Config configures one authored world.
type Config struct {
	Base      *levels.Level
	Resolver  levels.AssetResolver
	Authority AuthorityProvider
	Occupancy OccupancyProvider
	Apply     ApplyFunc
	Styles    []string
	TileKinds []string
	Items     []string
}
