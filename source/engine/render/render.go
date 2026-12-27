package render

const (
	TextureFormatPNG   TextureFormat = 1
	TextureFormatRGBA8 TextureFormat = 2
)

const (
	BlendReplace BlendMode = iota
	BlendAlpha
	BlendMultiply
	BlendAdd
	BlendMultiply2
)

// MaterialLayerFlagSurface marks the packed tangent-space surface map slot.
const MaterialLayerFlagSurface uint32 = 1 << 30

// MaterialLayerFlagUnlit draws albedo without lighting or tone mapping.
const MaterialLayerFlagUnlit uint32 = 1 << 29

const (
	LightPoint LightType = "point"
	LightSpot  LightType = "spot"
)
