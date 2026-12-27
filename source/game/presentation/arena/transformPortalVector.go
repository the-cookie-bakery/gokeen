package arena

import maths "gokeen/engine/mathematics"
import "gokeen/game/session"

func transformPortalVector(v maths.Vec3, src_yaw, dst_yaw float32) maths.Vec3 {
	return session.TransformPortalDirection(v, src_yaw, dst_yaw)
}
