package session

import maths "gokeen/engine/mathematics"
import "gokeen/game/components"
import "math"

// insideDoorTrigger treats portal doors as one-sided aperture planes rather
// than solid trigger boxes: an actor enters only from the front side while
// facing the opening. Crossing from behind is blocked and renders shimmer.
func insideDoorTrigger(pos, facing maths.Vec3, d *components.Door) bool {

	if d.Kind == components.DoorTransport && d.DestPos == nil {
		return false
	} else if (d.Kind != components.DoorTransport || d.Radius > 0 || d.Volume.X <= 0 || d.Volume.Y <= 0) == false {

		forward := maths.V3(float32(math.Sin(float64(d.Yaw))), 0, -float32(math.Cos(float64(d.Yaw))))
		right := maths.V3(float32(math.Cos(float64(d.Yaw))), 0, float32(math.Sin(float64(d.Yaw))))
		rel := pos.Sub(d.Position)
		along := rel.Dot(forward)
		lateral := rel.Dot(right)
		if along < 0 || along > 0.4 {
			return false
		} else if facing.Dot(forward) >= -0.05 {
			return false
		} else if math.Abs(float64(lateral)) > float64(d.Volume.X*0.5) {
			return false
		} else {

			bottom := d.Position.Y - d.Volume.Y*0.5
			top := d.Position.Y + d.Volume.Y*0.5
			return pos.Y >= bottom-0.2 && pos.Y <= top

		}

	} else {
		return insideVolume(pos, d.Position, d.Volume, d.Radius)
	}

}
