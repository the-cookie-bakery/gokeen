package levels

import "gokeen/assets"
import "gokeen/engine/animations"

type StoreResolver struct {
	Store *assets.Store
}

func (r StoreResolver) TileStyle(id string) assets.Style {

	if r.Store != nil && r.Store.Pack() != nil {
		return r.Store.Pack().Styles[assets.StyleID(id)]
	} else {
		return assets.Style{}
	}

}

func (r StoreResolver) HasStyle(id string) bool {

	if (r.Store == nil || r.Store.Pack() == nil) == false {
		return r.Store.Pack().HasStyle(id)
	} else {
		return false
	}

}

func (r StoreResolver) HasMesh(id string) bool {

	if (r.Store == nil || r.Store.Pack() == nil) == false {

		_, ok := r.Store.Pack().Meshes[assets.MeshID(id)]
		return ok

	} else {
		return false
	}

}

func (r StoreResolver) HasMaterial(id string) bool {

	if (r.Store == nil || r.Store.Pack() == nil) == false {

		_, ok := r.Store.Pack().Materials[assets.MaterialID(id)]
		return ok

	} else {
		return false
	}

}

func (r StoreResolver) HasTexture(id string) bool {

	if (r.Store == nil || r.Store.Pack() == nil) == false {

		_, ok := r.Store.Pack().Textures[assets.TextureID(id)]
		return ok

	} else {
		return false
	}

}

func (r StoreResolver) HasSkeleton(id string) bool {

	if (r.Store == nil || r.Store.Pack() == nil) == false {

		_, ok := r.Store.Pack().Skeletons[animations.SkeletonID(id)]
		return ok

	} else {
		return false
	}

}

func (r StoreResolver) HasClip(id string) bool {

	if (r.Store == nil || r.Store.Pack() == nil) == false {

		_, ok := r.Store.Pack().Clips[animations.ClipID(id)]
		return ok

	} else {
		return false
	}

}
