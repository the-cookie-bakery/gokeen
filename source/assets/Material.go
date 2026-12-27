package assets

type Material struct {
	ID          MaterialID
	Name        string
	BaseColor   [4]float32
	Specular    [3]float32
	Shininess   float32
	Emissive    [3]float32
	AlphaMode   AlphaMode
	AlphaCutoff float32
	DoubleSided bool
	Layers      []MaterialLayer
}
