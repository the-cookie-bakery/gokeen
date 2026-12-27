package assets

type MaterialLayer struct {
	Texture TextureID
	UVSet   uint8
	Blend   BlendMode
	Flags   uint32
}
