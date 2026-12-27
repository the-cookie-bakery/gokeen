package assets

import "sort"

func sortedTextureIDs(m map[TextureID]Texture) []TextureID {

	ids := make([]TextureID, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids

}
