package session

import maths "gokeen/engine/mathematics"

func rayActor(origin, dir maths.Vec3, a *Actor, max_dist float32) (float32, bool, bool) {

	if a.Evading() == true {
		return 0, false, false
	} else {

		p := profiles[a.Kind]
		hit_radius := p.Radius * 0.75
		a_point := a.Position.Add(mathsV3(0, p.Radius, 0))
		b_point := a.Position.Add(mathsV3(0, p.Height-p.Radius*0.9, 0))
		body_dist, body_ok := rayVerticalCapsule(origin, dir, a_point, b_point, hit_radius, max_dist)
		head_center := a.Position.Add(mathsV3(0, p.HeadHeight, 0))
		head_dist, head_ok := raySphere(origin, dir, head_center, p.HeadRadius)
		if body_ok && body_dist > max_dist {
			body_ok = false
		}
		if head_ok && head_dist > max_dist {
			head_ok = false
		}
		if body_ok == false && head_ok == false {
			return 0, false, false
		} else if head_ok && (body_ok == false || head_dist <= body_dist+0.02) {
			return head_dist, true, true
		} else {
			return body_dist, false, true
		}

	}

}
