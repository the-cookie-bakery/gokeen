package editor

import "gokeen/levels"
import "fmt"

func nextEntityID(level *levels.Level, type_name string) string {

	used := make(map[string]bool, len(level.Entities))
	for _, e := range level.Entities {
		used[e.ID] = true
	}
	for n := 1; n < 10000; n++ {

		id := fmt.Sprintf("%s_%02d", type_name, n)
		if used[id] == false {
			return id
		}

	}
	return fmt.Sprintf("%s_%d", type_name, len(level.Entities)+1)

}
