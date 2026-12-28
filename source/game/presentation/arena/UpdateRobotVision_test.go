package arena

import "gokeen/engine/fx"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"
import "gokeen/game/session"
import "testing"

func visionTestWorld() *physics.Mesh {

	const s = float32(30)
	a, b, c, d := maths.V3(-s, 0, -s), maths.V3(s, 0, -s), maths.V3(s, 0, s), maths.V3(-s, 0, s)
	return physics.NewMesh([]physics.Triangle{{A: a, B: c, C: b}, {A: a, B: d, C: c}})

}

func TestRobotSearchLightProjectsOntoFloor(t *testing.T) {

	a := &session.Actor{ID: 1, Kind: session.KindRobot, Team: session.TeamAlien, Alive: true, Position: maths.V3(0, .05, 0), Yaw: maths.Pi}
	v := &Visual{actor: a}
	uv := visionFlatUV()
	var verts []fx.Vertex
	appendRobotSearchLight(v, visionTestWorld(), uv, &verts)
	if len(verts) == 0 {
		t.Fatal("searchlight produced no projected geometry")
	}

}

func TestRobotLaserPointsAtVisibleTarget(t *testing.T) {

	a := &session.Actor{ID: 1, Kind: session.KindRobot, Team: session.TeamAlien, Alive: true, Position: maths.V3(0, .05, 0), Yaw: maths.Pi}
	target := &session.Actor{ID: 0, Kind: session.KindKeen, Team: session.TeamKeen, Alive: true, Position: maths.V3(0, .05, 8)}
	a.Focus = target.ID + 1
	lookup := func(id session.ActorID) *session.Actor {

		if id == target.ID {
			return target
		}
		return nil

	}
	v := &Visual{actor: a, robotBeam: 1}
	uv := visionFlatUV()
	var beams []fx.OverlayBeam
	var verts []fx.Vertex
	appendRobotLaser(v, visionTestWorld(), lookup, uv, &beams, &verts)
	if v.robotLastSeenValid == false || len(beams) != 2 || len(verts) == 0 {
		t.Fatalf("laser missing: lastSeen=%v beams=%d verts=%d", v.robotLastSeenValid, len(beams), len(verts))
	}
	sys := fx.NewSystem(1)
	sys.SetOverlay(verts)
	sys.SetOverlayBeams(beams)
	sys.Build(maths.V3(0, 2, -5), maths.V3(1, 0, 0), maths.V3(0, 1, 0))
	if len(sys.Additive) == 0 {
		t.Fatal("overlay geometry was not emitted into additive FX batch")
	}

}
