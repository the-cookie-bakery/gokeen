package assets

import "gokeen/engine/animations"
import "sort"

func sortedClipIDs(m map[animations.ClipID]animations.Clip) []animations.ClipID {

	ids := make([]animations.ClipID, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids

}
