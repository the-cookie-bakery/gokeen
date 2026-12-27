package menu

import "gokeen/assets"
import "sort"

func stylesFromStore(store *assets.Store) []assets.Style {

	if (store == nil || store.Pack() == nil) == false {

		var out []assets.Style
		for _, style := range store.Pack().Styles {

			if style.ID == "shared" {
				continue
			}
			out = append(out, style)

		}
		sort.SliceStable(out, func(i, j int) bool {

			gi, ei, ni := styleSortRank(out[i])
			gj, ej, nj := styleSortRank(out[j])
			if gi != gj {
				return gi < gj
			} else if ei != ej {
				return ei < ej
			} else if ni != nj {
				return ni < nj
			} else {
				return out[i].ID < out[j].ID
			}

		})
		return out

	} else {
		return nil
	}

}
