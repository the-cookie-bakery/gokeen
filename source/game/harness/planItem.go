package gameharness

type planItem struct {
	node            footNode
	placements      int
	steps           int
	index           int
	parent          *planItem
	action          string
	placementsAdded []Placement
	floors          map[gridCell]bool
}
