package arena

import gamehud "gokeen/game/presentation/hud"
import "gokeen/game/session"

// HandleEvents updates HUD feedback state from gameplay events.
func HandleEvents(events []session.Event, hud *gamehud.State, tracers []Tracer, human *session.Actor) {

	if hud == nil {
		return
	}
	for _, ev := range events {
		switch ev.Type {

		case session.EventShot:
			hud.RecoilTTL = 0.08

		case session.EventHit:
			if human != nil && ev.Target == human.ID {
				hud.DamageTTL = 0.45
			}
			if human != nil && ev.Actor == human.ID {

				hud.HitMarkerTTL = 0.12
				if ev.Headshot == true {
					hud.LastMessage = "HEADSHOT"
				} else {
					hud.LastMessage = "HIT"
				}
				hud.LastMessageTTL = 0.5

			}

		case session.EventKill:
			if human != nil && ev.Actor == human.ID {

				hud.LastMessage = "ALIEN DOWN"
				hud.LastMessageTTL = 1.0

			}

		case session.EventChargeStart:
			hud.ChargeAlertTTL = 0.7
			hud.LastMessage = "GARG CHARGING"
			hud.LastMessageTTL = 0.7

		case session.EventChargeImpact:
			hud.ShockTTL = 0.3
			hud.ShockDuration = 0.3
			hud.ShockStrength = 1.0
			hud.ShockRadius = 0.28
			hud.ShockCenter = ev.Point

		case session.EventReloadStart:
			if human != nil && ev.Actor == human.ID {

				hud.LastMessage = "RELOADING"
				hud.LastMessageTTL = 0.8

			}

		case session.EventTeleport:
			if human != nil && ev.Actor == human.ID {

				if ev.Direction.LengthSquared() > 1e-6 {
					hud.ViewYaw = session.YawFromDirection(ev.Direction)
				}
				hud.ViewPitch = 0
				hud.LastMessage = "TRANSPORTED"
				hud.LastMessageTTL = 0.8
				hud.Flash = 0.35

			}

		case session.EventRespawn:
			if human != nil && ev.Actor == human.ID {

				hud.ViewYaw = 0
				hud.ViewPitch = 0
				hud.LastMessage = "RESPAWNED"
				hud.LastMessageTTL = 1.0
				hud.Flash = 0.55

			}

		}
	}

}
