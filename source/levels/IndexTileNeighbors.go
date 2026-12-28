package levels

func IndexTileNeighbors(tiles []TileSpec) TileNeighbors {

	cells := make(TileNeighbors, len(tiles))
	for _, tile := range tiles {
		if tile.Kind != TileLight {
			cells[tile.Position] = tile.Variant
		}
	}
	return cells

}
