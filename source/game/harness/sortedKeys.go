package gameharness

import "sort"

func sortedKeys(values map[string]bool) []string {

	out := make([]string, 0, len(values))
	for key := range values {
		out = append(out, key)
	}
	sort.Strings(out)
	return out

}
