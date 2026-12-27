package render

import "gokeen/engine/animations"

// Resources is the engine-neutral resource lookup used by render backends.
type Resources interface {
	Mesh(id MeshID) (Mesh, error)

	Material(id MaterialID) (Material, error)

	Texture(id TextureID) (Texture, error)

	Skeleton(id animations.SkeletonID) (animations.Skeleton, error)

	Clip(id animations.ClipID) (animations.Clip, error)
}
