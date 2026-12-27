package arena

import maths "gokeen/engine/mathematics"
import gamehud "gokeen/game/presentation/hud"
import "gokeen/game/presentation/viewmodel"
import "gokeen/game/session"
import "math"

// ViewmodelInput converts local player/camera state into viewmodel input.
func ViewmodelInput(human *session.Actor, hud *gamehud.State) viewmodel.Input {

	var input viewmodel.Input
	if hud != nil {
		input.Yaw, input.Pitch = hud.ViewYaw, hud.ViewPitch
	}
	if human != nil {

		input.Alive = human.Alive
		input.Grounded = human.Grounded
		input.Reloading = human.Reloading
		input.ReloadTimer = human.ReloadTimer
		input.ReloadTime = human.Weapon.ReloadTime
		input.Speed = float32(math.Sqrt(float64(human.Velocity.X*human.Velocity.X + human.Velocity.Z*human.Velocity.Z)))
		if input.Speed > 0.001 {

			aim := session.AimDirection(human.Yaw, 0)
			right := aim.Cross(maths.V3(0, 1, 0))
			if right.LengthSquared() > 1e-6 {

				right = right.Normalize()
				input.Forward = (human.Velocity.X*aim.X + human.Velocity.Z*aim.Z) / input.Speed
				input.Strafe = (human.Velocity.X*right.X + human.Velocity.Z*right.Z) / input.Speed

			}

		}
		return input

	} else {
		return input
	}

}
