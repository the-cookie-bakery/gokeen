package session

import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"
import "gokeen/levels"
import "math"
import "testing"

func robotTestSession(t *testing.T, world *physics.Mesh, keen_pos, robot_pos maths.Vec3, robot_yaw float32) (*Session, *Actor, *Actor) {

	t.Helper()
	s, err := New(Config{Players: []PlayerConfig{{Name: "Keen"}}, RobotCount: 1}, world, levels.Rules{}, keen_pos, []SpawnMarker{
		{Kind: KindKeen, Position: keen_pos},
		{Kind: KindRobot, Position: robot_pos, Yaw: robot_yaw},
	})
	if err != nil {
		t.Fatal(err)
	}
	keen := s.ActorByOwner(0)
	keen.SpawnProtection = 0
	var robot *Actor
	for _, a := range s.Actors() {
		if a.Kind == KindRobot {

			robot = a
			break

		}
	}
	if robot == nil {
		t.Fatal("missing robot")
	}
	return s, keen, robot

}

func TestRobotVisionRejectsTargetsOutsideFov(t *testing.T) {

	const dt = float32(1.0 / 120.0)
	// Robot faces -Z. Keen is 30 degrees off the head axis, beyond the 22.5
	// degree half-angle.
	s, keen, robot := robotTestSession(t, flatWorld(), mathsV3(5, .05, -8.66), mathsV3(0, .05, 0), 0)
	fired := 0
	for i := 0; i < 120; i++ {
		for _, ev := range s.Step(dt) {
			if ev.Actor == robot.ID && ev.Type == EventPlasma {
				fired++
			}
		}
	}
	if robot.Focus != 0 || robot.RobotState != RobotPatrol || fired != 0 {
		t.Fatalf("outside-FOV target acquired: focus=%d state=%d fired=%d", robot.Focus, robot.RobotState, fired)
	}
	if keen.Alive == false {
		t.Fatal("unexpected Keen death")
	}

}

func TestRobotVisionAcquiresTargetsInsideFov(t *testing.T) {

	const dt = float32(1.0 / 120.0)
	// 20 degrees off the head axis is inside the 22.5 degree half-angle.
	s, keen, robot := robotTestSession(t, flatWorld(), mathsV3(2.736, .05, -7.518), mathsV3(0, .05, 0), 0)
	s.Step(dt)
	if robot.Focus != keen.ID+1 || robot.RobotState != RobotAim {
		t.Fatalf("inside-FOV target not acquired: focus=%d want=%d state=%d", robot.Focus, keen.ID+1, robot.RobotState)
	}

}

func TestRobotVisionBlockedByWorldGeometry(t *testing.T) {

	const dt = float32(1.0 / 120.0)
	// Floor plus a 6 m wide wall at z=-4 between the robot (-8) and Keen (0).
	wall := []physics.Triangle{
		{A: mathsV3(-3, 0, -4), B: mathsV3(3, 0, -4), C: mathsV3(3, 4, -4)},
		{A: mathsV3(-3, 0, -4), B: mathsV3(3, 4, -4), C: mathsV3(-3, 4, -4)},
	}
	world := physics.NewMesh(append(flatTriangles(), wall...))
	sim, _, robot := robotTestSession(t, world, mathsV3(0, .05, 0), mathsV3(0, .05, -8), maths.Pi)
	fired := 0
	for i := 0; i < 180; i++ {
		for _, ev := range sim.Step(dt) {
			if ev.Actor == robot.ID && ev.Type == EventPlasma {
				fired++
			}
		}
	}
	if robot.Focus != 0 || fired != 0 {
		t.Fatalf("occluded target acquired: focus=%d fired=%d", robot.Focus, fired)
	}

}

func TestRobotAimDelayBeforeFiring(t *testing.T) {

	const dt = float32(1.0 / 120.0)
	s, _, robot := robotTestSession(t, flatWorld(), mathsV3(0, .05, 0), mathsV3(0, .05, -8), maths.Pi)
	var first float32
	elapsed := float32(0)
	for i := 0; i < 240 && first == 0; i++ {

		elapsed += dt
		for _, ev := range s.Step(dt) {
			if ev.Actor == robot.ID && ev.Type == EventPlasma && first == 0 {
				first = elapsed
			}
		}

	}
	if first < .98 || first > 1.1 {
		t.Fatalf("first plasma at %.3fs, want about 1.0s", first)
	}
	if robot.RobotAimTimer != 0 {
		t.Fatalf("aim timer still %.3f after firing", robot.RobotAimTimer)
	}

}

func TestRobotHoldsLockAndStopsFiringWhenTargetHidden(t *testing.T) {

	const dt = float32(1.0 / 120.0)
	s, keen, robot := robotTestSession(t, flatWorld(), mathsV3(0, .05, 0), mathsV3(0, .05, -8), maths.Pi)
	s.Step(dt)
	if robot.Focus == 0 {
		t.Fatal("robot did not lock onto Keen")
	}
	yaw := robot.Yaw
	keen.Position = mathsV3(0, .05, -12) // behind the robot, outside its FOV
	fired := 0
	for i := 0; i < 120*4.8; i++ {
		for _, ev := range s.Step(dt) {
			if ev.Actor == robot.ID && ev.Type == EventPlasma {
				fired++
			}
		}
	}
	if fired != 0 {
		t.Fatalf("robot fired %d times while target hidden", fired)
	}
	if robot.Focus == 0 || robot.RobotState != RobotAim {
		t.Fatalf("robot dropped lock before 5s: focus=%d state=%d", robot.Focus, robot.RobotState)
	}
	if robot.Yaw != yaw {
		t.Fatalf("robot followed hidden target: yaw=%v want %v", robot.Yaw, yaw)
	}
	// Target reappears inside the FOV before the 5 second timer expires.
	keen.Position = mathsV3(0, .05, 0)
	resumed := false
	for i := 0; i < 12; i++ {
		for _, ev := range s.Step(dt) {
			if ev.Actor == robot.ID && ev.Type == EventPlasma {
				resumed = true
			}
		}
	}
	if resumed == false {
		t.Fatal("robot did not resume firing after target reappeared")
	}

}

func TestRobotSeesOverHalfHeightCover(t *testing.T) {

	const dt = float32(1.0 / 120.0)
	// 1 m cover near Keen blocks a ray to Keen's centre but not to Keen's eye.
	tris := append(flatTriangles(), boxTriangles(mathsV3(-1, 0, -1.2), mathsV3(1, 1, -.2))...)
	world := physics.NewMesh(tris)
	s, keen, robot := robotTestSession(t, world, mathsV3(0, .05, 0), mathsV3(0, .05, -8), maths.Pi)
	fired := 0
	for i := 0; i < 240; i++ {
		for _, ev := range s.Step(dt) {
			if ev.Actor == robot.ID && ev.Type == EventPlasma {
				fired++
			}
		}
	}
	if robot.Focus != keen.ID+1 || fired == 0 {
		t.Fatalf("robot failed to see/shoot over half-height cover: focus=%d fired=%d", robot.Focus, fired)
	}

}

func TestRobotDropsFocusAfterFiveSecondsHidden(t *testing.T) {

	const dt = float32(1.0 / 120.0)
	s, keen, robot := robotTestSession(t, flatWorld(), mathsV3(0, .05, 0), mathsV3(0, .05, -8), maths.Pi)
	s.Step(dt)
	if robot.Focus == 0 {
		t.Fatal("robot did not lock onto Keen")
	}
	keen.Position = mathsV3(0, .05, -12)
	for i := 0; i < 120*5.15; i++ {
		s.Step(dt)
	}
	if robot.Focus != 0 || robot.RobotState != RobotPatrol {
		t.Fatalf("robot kept hidden focus after 5s: focus=%d state=%d", robot.Focus, robot.RobotState)
	}

}

func TestRobotLooksTowardShotSourceWhenHit(t *testing.T) {

	const dt = float32(1.0 / 120.0)
	// Robot faces -Z while Keen shoots it from behind (+Z).
	s, keen, robot := robotTestSession(t, flatWorld(), mathsV3(0, .05, 8), mathsV3(0, .05, 0), 0)
	robot.SpawnProtection = 0
	s.applyDamage(robot, keen, 10, false, robot.Center(), mathsV3(0, 0, -1))
	if math.Abs(float64(wrapAngle(robot.Yaw-maths.Pi))) > 1e-3 {
		t.Fatalf("robot yaw after hit = %.3f, want %.3f", robot.Yaw, maths.Pi)
	}
	if robot.Focus != 0 || robot.RobotState != RobotPatrol {
		t.Fatalf("hit reaction should only turn the robot toward the shot: focus=%d state=%d", robot.Focus, robot.RobotState)
	}
	s.Step(dt)
	if robot.Focus != keen.ID+1 || robot.RobotState != RobotAim {
		t.Fatalf("robot did not acquire shooter after turning: focus=%d want=%d state=%d", robot.Focus, keen.ID+1, robot.RobotState)
	}

}

func TestRobotHitWhileAimedKeepsAimProgress(t *testing.T) {

	const dt = float32(1.0 / 120.0)
	s, keen, robot := robotTestSession(t, flatWorld(), mathsV3(0, .05, 0), mathsV3(0, .05, -8), maths.Pi)
	s.Step(dt)
	for i := 0; i < 60; i++ {
		s.Step(dt)
	}
	before := robot.RobotAimTimer
	robot.SpawnProtection = 0
	s.applyDamage(robot, keen, 10, false, robot.Center(), mathsV3(0, 0, 1))
	if robot.RobotState != RobotAim || robot.Focus != keen.ID+1 {
		t.Fatalf("hit from focused target cleared aim: focus=%d state=%d", robot.Focus, robot.RobotState)
	}
	if robot.RobotAimTimer != before {
		t.Fatalf("hit from focused target changed aim timer: before=%.3f after=%.3f", before, robot.RobotAimTimer)
	}

}

func boxTriangles(min, max maths.Vec3) []physics.Triangle {

	p000 := mathsV3(min.X, min.Y, min.Z)
	p100 := mathsV3(max.X, min.Y, min.Z)
	p110 := mathsV3(max.X, max.Y, min.Z)
	p010 := mathsV3(min.X, max.Y, min.Z)
	p001 := mathsV3(min.X, min.Y, max.Z)
	p101 := mathsV3(max.X, min.Y, max.Z)
	p111 := mathsV3(max.X, max.Y, max.Z)
	p011 := mathsV3(min.X, max.Y, max.Z)
	quad := func(a, b, c, d maths.Vec3) []physics.Triangle {

		return []physics.Triangle{{A: a, B: b, C: c}, {A: a, B: c, C: d}}

	}
	var out []physics.Triangle
	out = append(out, quad(p001, p101, p111, p011)...)
	out = append(out, quad(p100, p000, p010, p110)...)
	out = append(out, quad(p000, p001, p011, p010)...)
	out = append(out, quad(p101, p100, p110, p111)...)
	out = append(out, quad(p010, p011, p111, p110)...)
	out = append(out, quad(p000, p100, p101, p001)...)
	return out

}

func flatTriangles() []physics.Triangle {

	const s = float32(30)
	a, b, c, d := mathsV3(-s, 0, -s), mathsV3(s, 0, -s), mathsV3(s, 0, s), mathsV3(-s, 0, s)
	return []physics.Triangle{{A: a, B: c, C: b}, {A: a, B: d, C: c}}

}
