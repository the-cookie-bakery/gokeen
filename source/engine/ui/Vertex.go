package ui

// Vertex is a screen-space UI vertex. Positions are in pixels with a top-left
// origin; the renderer converts them to Vulkan NDC using the current extent.
type Vertex struct {
	Pos   [2]float32
	UV    [2]float32
	Color [4]float32
}
