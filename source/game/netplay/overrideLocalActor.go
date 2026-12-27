package netplay

import "gokeen/game/session"

func overrideLocalActor(out, latest session.Snapshot, local_index int) session.Snapshot {

	var local *session.Actor
	for i := range latest.Actors {
		if latest.Actors[i].Kind == session.KindKeen && latest.Actors[i].Owner == local_index {

			a := latest.Actors[i]
			local = &a
			break

		}
	}
	if local != nil {

		for i := range out.Actors {
			if out.Actors[i].ID == local.ID {

				out.Actors[i] = *local
				return out

			}
		}
		// The local actor was not present in the older snapshot (first snapshot
		// after join): append it from the latest state.
		out.Actors = append(out.Actors, *local)
		return out

	} else {
		return out
	}

}
