package assets

import "gokeen/engine/animations"
import "sort"

func sortedSkeletonIDs(m map[animations.SkeletonID]animations.Skeleton) []animations.SkeletonID {

	ids := make([]animations.SkeletonID, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids

}
