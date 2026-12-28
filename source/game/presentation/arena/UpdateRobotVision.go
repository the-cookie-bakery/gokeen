package arena

import "gokeen/engine/fx"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"
import "gokeen/game/session"

const (
	robotVisionColumns = 17
	robotVisionRows    = 6
)

var robotVisionPitches = [robotVisionRows]float32{
	-6.5 * maths.DegToRad,
	-10.5 * maths.DegToRad,
	-15.5 * maths.DegToRad,
	-22 * maths.DegToRad,
	-30 * maths.DegToRad,
	-38 * maths.DegToRad,
}

// UpdateRobotVision builds the persistent searchlight wedges and laser
// pointers for all visible robots. Geometry is world-space and clipped by the
// level collision space so portal views receive the same overlay.
func UpdateRobotVision(sys *fx.System, space physics.Space, visuals []*Visual, lookup func(session.ActorID) *session.Actor) {

	if sys == nil {
		return
	}
	flat_uv := visionFlatUV()
	var verts []fx.Vertex
	var beams []fx.OverlayBeam
	for _, v := range visuals {

		if v == nil || v.robot == nil || v.actor == nil {
			continue
		}
		a := v.actor
		if a.Kind != session.KindRobot || a.Alive == false {
			continue
		}
		appendRobotSearchLight(v, space, flat_uv, &verts)
		appendRobotLaser(v, space, lookup, flat_uv, &beams, &verts)

	}
	sys.SetOverlay(verts)
	sys.SetOverlayBeams(beams)

}
