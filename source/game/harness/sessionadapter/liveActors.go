package sessionadapter

import gameharness "gokeen/game/harness"
import "gokeen/game/session"
import "gokeen/levels"
import "math"
import "strconv"

func liveActors(sim *session.Session) []gameharness.ActorView {

	actors := sim.Actors()
	out := make([]gameharness.ActorView, 0, len(actors))
	for _, actor := range actors {

		if actor == nil || actor.Alive == false {
			continue
		}
		profile := actor.Profile()
		position := levels.Vec3{float32(actor.Position.X), float32(actor.Position.Y), float32(actor.Position.Z)}
		height := profile.Height
		if math.IsNaN(float64(height)) || height <= 0 {
			height = 1.6
		}
		out = append(out, gameharness.ActorView{
			ID: strconv.FormatUint(uint64(actor.ID), 10), Position: position, Radius: profile.Radius, Height: height,
		})

	}
	return out

}
