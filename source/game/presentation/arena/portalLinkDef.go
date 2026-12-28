package arena

import maths "gokeen/engine/mathematics"

type portalLinkDef struct {
	center     maths.Vec3
	srcYaw     float32
	exitCenter maths.Vec3
	dstYaw     float32
	w, h       float32
	tint       [4]float32
	exitOnly   bool
}

// portalFrontFacing reports whether eye is on the active/front side of the
// source aperture. Back-facing surfaces render the shimmer fallback.
func portalFrontFacing(eye maths.Vec3, l portalLinkDef) bool {
	return eye.Sub(l.center).Dot(portalForward(l.srcYaw)) > 0
}

// portalLinkHasView reports whether the link renders a destination view.
// Exit-only gateways and back-facing portals use shimmer instead.
func portalLinkHasView(eye maths.Vec3, l portalLinkDef) bool {
	return !l.exitOnly && portalFrontFacing(eye, l)
}
