package fx

// BloodVertex is consumed by the lit blood decal pipeline. It is deliberately
// separate from Vertex so existing particle pipelines keep their layout.
type BloodVertex struct {
	Pos    [3]float32
	Normal [3]float32
	UV     [2]float32
	Color  [4]float32 // rgb = species tint, a = coverage
	Params [4]float32 // x = wetness, y = dryness, z/w reserved
}
