package assets

type Texture struct {
	ID     TextureID
	Name   string
	Width  uint32
	Height uint32
	Format TextureFormat
	Data   []byte
}
