package arena

import (
	"math"

	engcamera "gokeen/engine/camera"
	maths "gokeen/engine/mathematics"
	"gokeen/engine/renderers/vulkan"
	gamehud "gokeen/game/presentation/hud"
	"gokeen/game/presentation/viewmodel"
	"gokeen/game/session"
	"gokeen/levels"
)

type SpawnAngles struct {
	Pitch, Yaw float32
}

// SpawnAnglesFor returns the level's authored spawn yaw/pitch in radians.
func SpawnAnglesFor(level *levels.Level) SpawnAngles {
	if level == nil {
		return SpawnAngles{}
	}
	r := level.Spawn.Rotation
	return SpawnAngles{Pitch: r[0] * maths.DegToRad, Yaw: r[1] * maths.DegToRad}
}

// ScoreLabels chooses mode-specific score strip labels.
func ScoreLabels(mode levels.Mode) (string, string) {
	switch mode {
	case levels.ModeCampaign:
		return "SCORE", "FOES"
	case levels.ModeCoop:
		return "TEAM", "ALIENS"
	default:
		return "KEENS", "ALIENS"
	}
}

// NewHUD creates arena HUD state initialized for a level.
func NewHUD(level *levels.Level) gamehud.State {
	left, right := ScoreLabels(level.EffectiveMode())
	angles := SpawnAnglesFor(level)
	return gamehud.State{LeftLabel: left, RightLabel: right, ViewYaw: angles.Yaw}
}

// ScreenFX converts HUD feedback timers into composite post effects.
func ScreenFX(hud *gamehud.State, human *session.Actor, vp maths.Mat4) vulkan.ScreenFX {
	var out vulkan.ScreenFX
	if hud == nil {
		return out
	}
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
}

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
				if ev.Headshot {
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
	targetFade := float32(0)
	if human != nil && !human.Alive {
		targetFade = 0.6
	}
	hud.Fade += (targetFade - hud.Fade) * float32(1-math.Exp(-float64(dt*10)))
}

// ViewmodelInput converts local player/camera state into viewmodel input.
func ViewmodelInput(human *session.Actor, hud *gamehud.State) viewmodel.Input {
	var input viewmodel.Input
	if hud != nil {
		input.Yaw, input.Pitch = hud.ViewYaw, hud.ViewPitch
	}
	if human == nil {
		return input
	}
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
}

// Ensure camera mode types remain referenced by the package API.
var _ = engcamera.ModeFirstPerson
