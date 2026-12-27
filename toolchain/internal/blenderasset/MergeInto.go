package blenderasset

import "gokeen/assets"

// MergeInto adds all entries from src to dst, replacing matching IDs.
func MergeInto(dst, src *assets.Pack) {

	for id, v := range src.Meshes {
		dst.Meshes[id] = v
	}
	for id, v := range src.Materials {
		dst.Materials[id] = v
	}
	for id, v := range src.Textures {
		dst.Textures[id] = v
	}
	for id, v := range src.Skeletons {
		dst.Skeletons[id] = v
	}
	for id, v := range src.Clips {
		dst.Clips[id] = v
	}
	for id, v := range src.Audio {
		dst.Audio[id] = v
	}
	for id, v := range src.Styles {
		dst.Styles[id] = v
	}

}
