package gameharness

// Budget limits objects owned by one principal. Non-positive values use the
// defaults chosen by the world when it is constructed.
type Budget struct {
	MaxOwned    int `json:"max_owned,omitempty"`
	MaxTiles    int `json:"max_tiles,omitempty"`
	MaxItems    int `json:"max_items,omitempty"`
	MaxEntities int `json:"max_entities,omitempty"`
}
