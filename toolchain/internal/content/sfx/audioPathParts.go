package sfx

import "strings"

func audioPathParts(def Definition) (group, name string) {

	last := string(def.ID)
	if i := strings.LastIndex(last, "/"); i >= 0 {
		last = last[i+1:]
	}
	group = def.Group
	name = strings.TrimPrefix(last, group+"_")
	return group, name

}
