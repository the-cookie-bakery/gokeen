package levels

func IsHazard(kind string) bool {
	return kind == TileHazard || kind == TileFire || kind == TileWater || kind == TilePatPat
}
