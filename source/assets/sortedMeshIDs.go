package assets

import "sort"

func sortedMeshIDs(m map[MeshID]Mesh) []MeshID {

	ids := make([]MeshID, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids

}
