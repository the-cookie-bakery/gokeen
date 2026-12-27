package fx

// bloodBlob describes one metaball used to generate a liquid mask. x/y are
// cell-local coordinates in [-1,1], rx/ry are radii, rot is in radians.
type bloodBlob struct {
	x, y, rx, ry, rot float64
}
