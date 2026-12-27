package arena

import maths "gokeen/engine/mathematics"

func updateRobotVisual(v *Visual, scales Scales, dt float32) {
	v.tickImpulses(dt)
	a, inst := v.actor, v.robot
	state := "think"
	speed := float32(1)
	locked := a.Alive && a.Focus != 0
	if locked && !v.robotLocked {
		v.attackTtl = .36
	}
	v.robotLocked = locked
	switch {
	case !a.Alive:
		v.deadFor += dt
		state = "die"
		if v.deadFor >= .6 {
			state = "dead"
		}
	case v.hitTtl > 0:
		state = "hurt"
	case v.fireTtl > 0:
		state = "attack"
	case v.robotLocked && v.attackTtl > 0:
		state = "alert"
	case v.robotLocked:
		state = "aim"
	case a.Velocity.LengthSquared() > .04:
		state = "run"
		speed = a.Velocity.Length() * .8 / (2 * maths.Pi * .24 * scales.RobotScale)
	}
	if a.Alive {
		v.deadFor = 0
	}
	inst.SetClip(state)
	inst.SetSpeed(speed)
	inst.Update(dt)
	scale := scales.RobotScale
	inst.SetTransform(maths.M4Translate(a.Position.Add(maths.V3(0, scales.RobotOffset, 0))).
		Mul(maths.M4Rotation(actorVisualRotation(a))).Mul(maths.M4Scale(maths.V3(scale, scale, scale))))
}
