package sfx

import "gokeen/assets"

// SourceAssets lists the WAV source files written by WriteSources.
func SourceAssets() []assets.SourceAsset {

	defs := Clips()
	out := make([]assets.SourceAsset, 0, len(defs))
	for _, def := range defs {

		group, name := audioPathParts(def)
		out = append(out, assets.SourceAsset{
			ID:       string(def.ID),
			Kind:     "audio",
			Style:    "shared",
			Category: "audio",
			Group:    group,
			Path:     audioSourceRelativePath(group, name),
		})

	}
	return out

}
