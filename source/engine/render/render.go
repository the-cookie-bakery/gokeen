package render

import "gokeen/engine/animations"
import maths "gokeen/engine/mathematics"

// MeshID identifies a renderable mesh resource.
type MeshID string

// MaterialID identifies a material resource.
type MaterialID string

// TextureID identifies a texture resource.
type TextureID string

// TextureFormat selects pixel decoding for a render texture.
type TextureFormat uint8

const (
	TextureFormatPNG   TextureFormat = 1
	TextureFormatRGBA8 TextureFormat = 2
)

// BlendMode mirrors the material layer blending modes.
type BlendMode uint8

const (
	BlendReplace BlendMode = iota
	BlendAlpha
	BlendMultiply
	BlendAdd
	BlendMultiply2
)

// MaterialLayerFlagSurface marks the packed tangent-space surface map slot.
const MaterialLayerFlagSurface uint32 = 1 << 30

// Vertex is the engine-neutral static mesh vertex layout (64 bytes).
type Vertex struct {
	Position    maths.Vec3
	Normal      maths.Vec3
	UV0         maths.Vec2
	UV1         maths.Vec2
	Color       [4]uint8
	BoneIndices [4]uint8
	BoneWeights [4]float32
}

// Submesh is a contiguous index range bound to one material.
type Submesh struct {
	Material   MaterialID
	IndexStart uint32
	IndexCount uint32
}

// Mesh is a renderable mesh resource.
type Mesh struct {
	ID        MeshID
	Name      string
	Bounds    maths.AABB
	Vertices  []Vertex
	Indices   []uint32
	Submeshes []Submesh
	Skeleton  animations.SkeletonID
}

// MaterialLayer references one texture slot on a material.
type MaterialLayer struct {
	Texture TextureID
	UVSet   uint8
	Blend   BlendMode
	Flags   uint32
}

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

// Texture holds encoded or RGBA8 pixel data.
type Texture struct {
	ID     TextureID
	Name   string
	Width  uint32
	Height uint32
	Format TextureFormat
	Data   []byte
}

// Resources is the engine-neutral resource lookup used by render backends.
type Resources interface {
	Mesh(id MeshID) (Mesh, error)

	Material(id MaterialID) (Material, error)

	Texture(id TextureID) (Texture, error)

	Skeleton(id animations.SkeletonID) (animations.Skeleton, error)

	Clip(id animations.ClipID) (animations.Clip, error)
}

// LightType selects point or spot light behavior.
type LightType string

const (
	LightPoint LightType = "point"
	LightSpot  LightType = "spot"
)

// Sun holds directional sunlight parameters.
type Sun struct {
	Direction maths.Vec3
	Color     [3]float32
	Intensity float32
}

// Fog holds exponential/range fog parameters.
type Fog struct {
	Color [3]float32
	Start float32
	End   float32
}

// Environment describes ambient, sun, and fog settings for a scene.
type Environment struct {
	Ambient [3]float32
	Sun     *Sun
	Fog     *Fog
}

// Light is one scene light source.
type Light struct {
	Type      LightType
	Position  maths.Vec3
	Direction maths.Vec3
	Color     [3]float32
	Intensity float32
	Range     float32
	InnerCone float32
	OuterCone float32
}

// Draw binds one mesh geometry range to a material and transform.
type Draw struct {
	Mesh       MeshID
	Material   MaterialID
	IndexStart uint32
	IndexCount uint32
	Model      maths.Mat4
}

// Scene is the engine-neutral description uploaded to a renderer.
type Scene struct {
	Resources        Resources
	Draws            []Draw
	FallbackMaterial MaterialID
	Environment      Environment
	Lights           []Light
}
