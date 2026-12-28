package levels

import "gokeen/assets"

const (
	TileFloor    = "floor"
	TileWall     = "wall"
	TileRamp     = "ramp"
	TileCover    = "cover"
	TileTunnel   = "tunnel"
	TileHigh     = "high"
	TileHazard   = "hazard"
	TileFire     = "fire"
	TileWater    = "water"
	TilePatPat   = "pat_pat"
	TilePlatform = "platform"
	TilePole     = "pole"
	TileLight    = "light"
)

const (
	LightWarm  = "warm"
	LightCool  = "cool"
	LightAlien = "alien"
)

var tileKindOrder = []string{TileFloor, TileWall, TileRamp, TileCover, TileTunnel, TileHigh, TileHazard, TilePlatform, TilePole, TileLight, TileFire, TileWater, TilePatPat}

const (
	TileVisualMeshID    assets.MeshID = "__level_tiles_visual"
	TileCollisionMeshID assets.MeshID = "__level_tiles_collision"
	tileUVTile                        = float32(1.0)
)

const (
	tileHighNegZ tileHighSide = iota + 1
	tileHighPosX
	tileHighPosZ
	tileHighNegX
)
