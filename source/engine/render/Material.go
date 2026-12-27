package render

// Material holds render parameters and texture layers.
type Material struct {
	ID        MaterialID
	Name      string
	BaseColor [4]float32
	Specular  [3]float32
	Shininess float32
	Emissive  [3]float32
	Layers    []MaterialLayer
}
