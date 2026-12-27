package editor

import "gokeen/levels"
import "fmt"

func nextTileID(level *levels.Level, kind string) string {

	used := make(map[string]bool, len(level.Tiles))
	for _, t := range level.Tiles {
		used[t.ID] = true
	}
	prefix := "tile_" + kind
	for n := 1; n < 100000; n++ {

		id := fmt.Sprintf("%s_%04d", prefix, n)
		if used[id] == false {
			return id
		}

	}
	return fmt.Sprintf("%s_%d", prefix, len(level.Tiles)+1)

}
