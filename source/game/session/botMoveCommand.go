package session

import maths "gokeen/engine/mathematics"
import "math"

func botMoveCommand(yaw float32, desired maths.Vec3) Command {

	if desired.LengthSquared() >= 1e-8 {

		desired = desired.Normalize()
		sy := float32(math.Sin(float64(yaw)))
		cy := float32(math.Cos(float64(yaw)))
		forward := maths.V3(sy, 0, -cy)
		right := maths.V3(cy, 0, sy)
		return Command{
			Forward: desired.Dot(forward),
			Strafe:  desired.Dot(right),
			Yaw:     yaw,
		}

	} else {
		return Command{Yaw: yaw}
	}

}
