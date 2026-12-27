package render

// MaterialLayer references one texture slot on a material.
type MaterialLayer struct {
	Texture TextureID
	UVSet   uint8
	Blend   BlendMode
	Flags   uint32
}
