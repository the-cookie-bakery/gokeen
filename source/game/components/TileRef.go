package components

// TileRef links an entity to a level grid tile.
type TileRef struct {
	Index        uint32
	Kind         string
	LightType    string
	LightVisible bool
}
