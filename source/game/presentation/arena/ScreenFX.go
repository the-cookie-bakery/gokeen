package arena

import maths "gokeen/engine/mathematics"
import "gokeen/engine/renderers/vulkan"
import gamehud "gokeen/game/presentation/hud"
import "gokeen/game/session"

// ScreenFX converts HUD feedback timers into composite post effects.
func ScreenFX(hud *gamehud.State, human *session.Actor, vp maths.Mat4) vulkan.ScreenFX {

	var out vulkan.ScreenFX
	if hud != nil {

		out.Damage = clamp01Value(hud.DamageTTL / 0.45)
		out.Flash = clamp01Value(hud.Flash)
		out.Fade = clamp01Value(hud.Fade)
		if human != nil && human.Alive && human.MaxHealth > 0 {

			frac := float32(human.Health) / float32(human.MaxHealth)
			if frac < 0.35 {
				out.LowHealth = clamp01Value((0.35 - frac) / 0.35)
			}

		}
		if hud.ShockTTL > 0 && hud.ShockDuration > 0 {

			ndc := vp.TransformPoint(hud.ShockCenter)
			u := ndc.X*0.5 + 0.5
			v := ndc.Y*0.5 + 0.5
			if u > -0.25 && u < 1.25 && v > -0.25 && v < 1.25 {

				out.ShockCenter = [2]float32{u, v}
				out.ShockRadius = hud.ShockRadius
				out.ShockStrength = clamp01Value(hud.ShockTTL/hud.ShockDuration) * hud.ShockStrength

			}

		}
		return out

	} else {
		return out
	}

}
