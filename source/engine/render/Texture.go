package render

// Texture holds encoded or RGBA8 pixel data.
type Texture struct {
	ID     TextureID
	Name   string
	Width  uint32
	Height uint32
	Format TextureFormat
	Data   []byte
}
