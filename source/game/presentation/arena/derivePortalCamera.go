package arena

import maths "gokeen/engine/mathematics"

func derivePortalCamera(parent portalCameraPose, link portalLinkDef, aspect float32) portalCameraPose {
	// Keep a normal near plane and clip geometry with an explicit clip plane at
	// the destination gateway. Moving the near plane by viewer distance sliced
	// side walls and door frames at oblique/nested angles.
	const near = float32(0.05)
	exit_forward := portalForward(link.dstYaw)
	clip_plane := [4]float32{
		exit_forward.X, exit_forward.Y, exit_forward.Z,
		-exit_forward.Dot(link.exitCenter),
	}
	eye := link.exitCenter.Add(transformPortalVector(parent.eye.Sub(link.center), link.srcYaw, link.dstYaw))
	aim := transformPortalVector(parent.aim, link.srcYaw, link.dstYaw)
	up := transformPortalVector(parent.up, link.srcYaw, link.dstYaw)
	if aim.LengthSquared() < 1e-6 {
		aim = maths.V3(0, 0, -1)
	}
	aim = aim.Normalize()
	if up.LengthSquared() < 1e-6 {
		up = maths.V3(0, 1, 0)
	}
	up = up.Normalize()
	view := maths.LookAtRH(eye, eye.Add(aim), up)
	proj := maths.PerspectiveRH(75*maths.DegToRad, aspect, near, portalFar)
	right := aim.Cross(up).Normalize()
	if right.LengthSquared() < 1e-6 {
		right = maths.V3(1, 0, 0)
	}
	return portalCameraPose{eye: eye, aim: aim, up: up, right: right, vp: proj.Mul(view), near: near, clipPlane: clip_plane}

}
