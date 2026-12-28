package arena

import "gokeen/engine/fx"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"
import "gokeen/game/session"

func appendRobotSearchLight(v *Visual, space physics.Space, uv [2]float32, dst *[]fx.Vertex) {

	a := v.actor
	search := float32(1) - v.robotBeam
	if search <= 0.02 || space == nil {
		return
	}
	origin := a.Eye()
	half := float32(session.RobotFovHalfAngle) * (1 - 0.92*v.robotBeam)
	var points [robotVisionColumns][robotVisionRows]maths.Vec3
	var colors [robotVisionColumns][robotVisionRows][4]float32
	var hits [robotVisionColumns][robotVisionRows]bool
	for c := 0; c < robotVisionColumns; c++ {

		t := float32(c) / float32(robotVisionColumns-1)
		yaw := a.Yaw - half + 2*half*t
		for r := 0; r < robotVisionRows; r++ {

			dir := session.AimDirection(yaw, robotVisionPitches[r])
			hit, ok := space.Raycast(maths.NewRay(origin, dir), float32(session.RobotVisionRange))
			if ok == false || hit.Distance > float32(session.RobotVisionRange)+.01 {
				continue
			}
			normal := hit.Normal
			if normal.LengthSquared() < 1e-6 {
				normal = maths.V3(0, 1, 0)
			} else {
				normal = normal.Normalize()
			}
			points[c][r] = hit.Point.Add(normal.Scale(.028))
			hits[c][r] = true
			fade := float32(1) - .55*hit.Distance/float32(session.RobotVisionRange)
			if fade < 0.1 {
				fade = 0.1
			}
			alpha := search * (.18 + .36*fade)
			colors[c][r] = [4]float32{1, .07, .04, alpha}

		}

	}
	for c := 0; c < robotVisionColumns-1; c++ {

		for r := 0; r < robotVisionRows-1; r++ {

			if hits[c][r] == false || hits[c+1][r] == false || hits[c+1][r+1] == false || hits[c][r+1] == false {
				continue
			}
			p00 := points[c][r]
			p10 := points[c+1][r]
			p11 := points[c+1][r+1]
			p01 := points[c][r+1]
			if p00.Distance(p10) > 3.5 || p10.Distance(p11) > 3.5 || p11.Distance(p01) > 3.5 || p01.Distance(p00) > 3.5 {
				continue
			}
			*dst = appendVisionVertex(*dst, p00, uv, colors[c][r])
			*dst = appendVisionVertex(*dst, p10, uv, colors[c+1][r])
			*dst = appendVisionVertex(*dst, p11, uv, colors[c+1][r+1])
			*dst = appendVisionVertex(*dst, p00, uv, colors[c][r])
			*dst = appendVisionVertex(*dst, p11, uv, colors[c+1][r+1])
			*dst = appendVisionVertex(*dst, p01, uv, colors[c][r+1])

		}

	}

}
