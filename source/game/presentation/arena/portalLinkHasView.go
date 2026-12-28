package arena

import maths "gokeen/engine/mathematics"

// portalLinkHasView reports whether the link renders a destination view.
// Exit-only gateways and back-facing portals use shimmer instead.
func portalLinkHasView(eye maths.Vec3, l portalLinkDef) bool {
	return !l.exitOnly && portalFrontFacing(eye, l)
}
