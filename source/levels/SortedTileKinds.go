package levels

import "sort"

// SortedTileKinds returns the tile kinds in the deterministic order used by
// editors and mesh builders.
func SortedTileKinds() []string {

	out := append([]string(nil), tileKindOrder...)
	sort.SliceStable(out, func(i, j int) bool { return out[i] < out[j] })
	return out

}
