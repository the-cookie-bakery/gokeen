package session

import maths "gokeen/engine/mathematics"

func aimConvergencePoint(s *Session, shooter *Actor, origin, dir maths.Vec3, max_dist float32) maths.Vec3 {

	if s == nil || dir.LengthSquared() < 1e-10 {

		return origin.Add(dir.Scale(max_dist))
	} else {

		dir = dir.Normalize()
		nearest := max_dist
		found := false
		if s.World != nil {
			if hit, ok := s.World.Raycast(maths.NewRay(origin, dir), nearest); ok == true {

				nearest = hit.Distance
				found = true

			}
		}
		for _, t := range s.actorList() {

			if t == nil || t.Alive == false || t == shooter {
				continue
			}
			if dist, _, ok := rayActor(origin, dir, t, nearest); ok == true && dist < nearest {

				nearest = dist
				found = true

			}

		}
		if found == false {

			nearest = max_dist

		}
		return origin.Add(dir.Scale(nearest))

	}

}
