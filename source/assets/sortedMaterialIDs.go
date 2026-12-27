package assets

import "sort"

func sortedMaterialIDs(m map[MaterialID]Material) []MaterialID {

	ids := make([]MaterialID, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids

}
