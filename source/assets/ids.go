package assets

const (
	TextureFormatPNG   TextureFormat = 1
	TextureFormatRGBA8 TextureFormat = 2
)

const (
	AlphaOpaque AlphaMode = iota
	AlphaMask
	AlphaBlend
)

const (
	BlendReplace BlendMode = iota
	BlendAlpha
	BlendMultiply
	BlendAdd
	BlendMultiply2
)

// MaterialLayerFlagSurface marks the packed tangent-space surface texture in
// the material's second texture slot. Channels are:
// R,G = normal XY (0..1, OpenGL +Y), B = roughness, A = metallic.
// The normal Z component is reconstructed in the shader.
const MaterialLayerFlagSurface uint32 = 1 << 30

// MaterialLayerFlagUnlit marks a material whose albedo is drawn without scene
// lighting or tone mapping so UI/palette art keeps its exact colors in-world.
const MaterialLayerFlagUnlit uint32 = 1 << 29
