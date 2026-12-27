package arena

import gamehud "gokeen/game/presentation/hud"
import "gokeen/game/session"
import "math"

// DecayHUD advances HUD timers and fade using frame dt.
func DecayHUD(hud *gamehud.State, dt float32, human *session.Actor) {

	if hud == nil {
		return
	}
	if hud.LastMessageTTL > 0 {
		hud.LastMessageTTL -= dt
	}
	if hud.HitMarkerTTL > 0 {
		hud.HitMarkerTTL -= dt
	}
	if hud.RecoilTTL > 0 {
		hud.RecoilTTL -= dt
	}
	if hud.ChargeAlertTTL > 0 {
		hud.ChargeAlertTTL -= dt
	}
	if hud.DamageTTL > 0 {
		hud.DamageTTL -= dt
	}
	if hud.ShockTTL > 0 {
		hud.ShockTTL -= dt
	}
	if hud.Flash > 0 {

		hud.Flash -= dt * 2.5
		if hud.Flash < 0 {
			hud.Flash = 0
		}

	}
	target_fade := float32(0)
	if human != nil && human.Alive == false {
		target_fade = 0.6
	}
	hud.Fade += (target_fade - hud.Fade) * float32(1-math.Exp(-float64(dt*10)))

}
