package fx

// Vertex is a world-space FX vertex consumed by the additive/alpha FX
// pipelines. Layout matches Vulkan vertex attributes (stride 44).
type Vertex struct {
	Pos    [3]float32
	UV     [2]float32
	Color  [4]float32
	Params [2]float32 // x = soft-particle distance in metres, y = depth tolerance
}
