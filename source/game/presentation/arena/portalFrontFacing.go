package arena

import maths "gokeen/engine/mathematics"

// portalFrontFacing reports whether eye is on the active/front side of the
// source aperture. Back-facing surfaces render the shimmer fallback.
func portalFrontFacing(eye maths.Vec3, l portalLinkDef) bool {
	return eye.Sub(l.center).Dot(portalForward(l.srcYaw)) > 0
}
