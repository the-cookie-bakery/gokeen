package editor

// Rect is a pixel-space UI rectangle.
type Rect struct {
	X, Y, W, H float32
}

// contains reports whether a point lies inside the rectangle.
func (r Rect) contains(x, y float32) bool {
	return x >= r.X && x <= r.X+r.W && y >= r.Y && y <= r.Y+r.H
}
