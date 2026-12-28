package gameharness

import "fmt"
import "sort"

func floorSignature(floors map[gridCell]bool) string {

	if len(floors) != 0 {

		cells := make([]gridCell, 0, len(floors))
		for cell := range floors {
			if floors[cell] == true {
				cells = append(cells, cell)
			}
		}
		sort.Slice(cells, func(i, j int) bool {

			if cells[i].X == cells[j].X {

				if cells[i].Y == cells[j].Y {
					return cells[i].Z < cells[j].Z
				} else {
					return cells[i].Y < cells[j].Y

				}
			} else {
				return cells[i].X < cells[j].X
			}

		})
		out := ""
		for _, cell := range cells {
			out += fmt.Sprintf("%d,%d,%d;", cell.X, cell.Y, cell.Z)
		}

		return out

	} else {
		return ""
	}

}
