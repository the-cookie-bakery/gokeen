package session

import maths "gokeen/engine/mathematics"

func actorOverlapsVolume(a *Actor, center, size maths.Vec3, radius float32) bool {

	prof := a.Profile()
	if radius > 0 {
		// Sphere vs actor vertical box.
		closest_y := clampFloat(center.Y, a.Position.Y, a.Position.Y+prof.Height)
		closest_x := clampFloat(center.X, a.Position.X-prof.Radius, a.Position.X+prof.Radius)
		closest_z := clampFloat(center.Z, a.Position.Z-prof.Radius, a.Position.Z+prof.Radius)
		d := maths.V3(center.X-closest_x, center.Y-closest_y, center.Z-closest_z)
		return d.LengthSquared() <= radius*radius

	}
	half_x, half_y, half_z := size.X*0.5, size.Y*0.5, size.Z*0.5
	return a.Position.X+prof.Radius > center.X-half_x &&
		a.Position.X-prof.Radius < center.X+half_x &&
		a.Position.Y+prof.Height > center.Y-half_y &&
		a.Position.Y < center.Y+half_y &&
		a.Position.Z+prof.Radius > center.Z-half_z &&
		a.Position.Z-prof.Radius < center.Z+half_z

}
