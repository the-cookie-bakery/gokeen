package levels

type AssetResolver interface {
	HasStyle(id string) bool
	HasMesh(id string) bool
	HasMaterial(id string) bool
	HasTexture(id string) bool
	HasSkeleton(id string) bool
	HasClip(id string) bool
}
