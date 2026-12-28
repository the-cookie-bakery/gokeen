package arena

import maths "gokeen/engine/mathematics"
import "gokeen/game/session"
import "gokeen/levels"

func updateRobotVisual(v *Visual, scales Scales, dt float32) {

	v.tickImpulses(dt)
	a, inst := v.actor, v.robot
	state := levels.StateThink
	speed := float32(1)
	locked := a.Alive && a.Focus != 0
	if locked && v.robotLocked == false {
		v.attackTtl = .36
	}
	v.robotLocked = locked
	if a.Alive == false {
		v.robotBeam = 0
	} else if locked == true {
		v.robotBeam += dt / float32(session.RobotAimDelay)
	} else {
		v.robotBeam -= dt / .35
	}
	if v.robotBeam < 0 {
		v.robotBeam = 0
	} else if v.robotBeam > 1 {
		v.robotBeam = 1
	}
	switch {

	case !a.Alive:
		v.deadFor += dt
		state = levels.StateDie
		if v.deadFor >= .6 {
			state = levels.StateDead
		}

	case v.hitTtl > 0:
		state = levels.StateHurt

	case v.fireTtl > 0:
		state = levels.StateAttack

	case v.robotLocked && v.attackTtl > 0:
		state = levels.StateAlert

	case v.robotLocked:
		state = levels.StateAim

	case a.Velocity.LengthSquared() > .04:
		state = levels.StateRun
		speed = a.Velocity.Length() * .8 / (2 * maths.Pi * .24 * scales.RobotScale)

	}
	if a.Alive == true {
		v.deadFor = 0
	}
	inst.SetClip(state)
	inst.SetSpeed(speed)
	inst.Update(dt)
	scale := scales.RobotScale
	inst.SetTransform(maths.M4Translate(a.Position.Add(maths.V3(0, scales.RobotOffset, 0))).
		Mul(maths.M4Rotation(actorVisualRotation(a))).Mul(maths.M4Scale(maths.V3(scale, scale, scale))))

}
