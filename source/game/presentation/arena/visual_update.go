package arena

import (
	"fmt"
	"math"

	"gokeen/engine/animations"
	maths "gokeen/engine/mathematics"
	"gokeen/game/presentation/hud"
	"gokeen/game/session"
	"gokeen/levels"
)

type gargVisualParams struct {
	scale   float32
	offsetY float32
}

func gargParams(_ *levels.Level, scale, offsetY float32) gargVisualParams {
	return gargVisualParams{scale: scale, offsetY: offsetY}
}

func arenaIdleBase(v *Visual, dt float32) []maths.Transform {
	if v.rigClip == nil || v.rigClip.Duration <= 0 {
		return nil
	}
	v.rigTime += dt
	dur := v.rigClip.Duration
	if v.rigTime >= dur {
		v.rigTime -= dur * float32(int(v.rigTime/dur))
	}
	return v.rig.BasePose(v.rigClip, v.rigTime)
}

func updateYorpVisual(v *Visual, scale, offsetY, dt float32, lookup func(session.ActorID) *session.Actor) {
	v.tickImpulses(dt)
	a := v.actor
	speed := float32(math.Sqrt(float64(a.Velocity.X*a.Velocity.X + a.Velocity.Z*a.Velocity.Z)))
	if !a.Alive {
		if v.deadFor == 0 {
			v.beginEnemyDeath()
		}
		v.deadFor += dt
		if !v.deadExploded {
			if !v.updateEnemyDeath(v.yorp, dt) {
				if v.deadFor == dt {
					v.yorp.ClearLocalPose()
					v.yorp.SetPaused(false)
					v.yorp.SetClip("die")
				}
				v.yorp.Update(dt)
			}
		} else {
			v.yorp.Update(dt)
		}
	} else {
		v.deadFor = 0
		v.deadExploded = false
		v.explodePending = false
		v.deathReady, v.splatterStarted, v.splatterFor, v.dissolve = false, false, 0, 0
		if v.rig == nil {
			// Fallback for assets without a usable rig.
			v.yorp.ClearLocalPose()
			if speed > 0.35 {
				v.yorp.SetPaused(false)
				v.yorp.SetClip("walk")
				v.yorp.SetSpeed(1.6)
			} else {
				v.yorp.SetClip("think")
				v.yorp.SetPaused(false)
				v.yorp.SetSpeed(1.0)
			}
			v.yorp.Update(dt)
		} else {
			lookDir, lookTarget, lookWeight := focusLookInput(a, lookup, scale, offsetY)
			v.rig.Update(dt, animations.LocomotionInput{
				Speed: speed, Airborne: !a.Grounded,
				LookDir: lookDir, LookWeight: lookWeight,
				LookTargetLocal: lookTarget, HasLookTarget: lookWeight > 0,
			})
			if v.eyeImpulsePending && v.hitTtl > 0 {
				dirLocal := worldToActorLocal(a, v.hitDir)
				v.rig.ImpulseEyes(1.1, dirLocal.X*1.8)
				v.eyeImpulsePending = false
			}
			var base []maths.Transform
			if speed <= 0.25 {
				base = arenaIdleBase(v, dt)
			}
			local := v.rig.Evaluate(base)
			v.applyFlinch(local, "pelvis", 0.9)
			if v.attackTtl > 0 {
				amt := clampValue(v.attackTtl/0.24, 0, 1)
				applyBodyPoseOffset(local, v.rigSkeleton, "pelvis", 0.22*amt*actorForwardSign(a.Kind), 0, 0, v.rigModelUnits(-0.015*amt))
			}
			v.applyZapConvulsion(local)
			v.yorp.SetLocalPose(local)
			v.yorp.Update(dt)
		}
	}
	v.applyZapState(v.yorp)
	if v.deadExploded {
		v.yorp.SetTransform(maths.M4Scale(maths.Vec3{}))
	} else {
		rot := actorVisualRotation(a)
		model := maths.M4Translate(a.Position.Add(maths.V3(0, offsetY, 0))).
			Mul(maths.M4Rotation(rot)).
			Mul(maths.M4Scale(maths.V3(scale, scale, scale)))
		v.yorp.SetTransform(model)
	}
}

func updateKeenVisual(v *Visual, scale, offsetY, dt float32) {
	v.tickImpulses(dt)
	a := v.actor
	speed := float32(math.Sqrt(float64(a.Velocity.X*a.Velocity.X + a.Velocity.Z*a.Velocity.Z)))
	if !a.Alive {
		v.deadFor += dt
		v.keen.ClearLocalPose()
		v.keen.SetPaused(false)
		v.keen.SetClip("die")
		v.keen.Update(dt)
	} else {
		v.deadFor = 0
		if v.rig == nil {
			v.keen.ClearLocalPose()
			switch {
			case !a.Grounded:
				v.keen.SetPaused(false)
				v.keen.SetClip("jump")
			case speed > 0.35:
				v.keen.SetPaused(false)
				v.keen.SetClip("walk")
			default:
				v.keen.SetClip("walk")
				v.keen.SetPaused(true)
			}
		} else {
			// Local forward is model -Z rotated by yaw.
			fwdX := float32(math.Sin(float64(a.Yaw)))
			fwdZ := -float32(math.Cos(float64(a.Yaw)))
			forward := a.Velocity.X*fwdX + a.Velocity.Z*fwdZ
			v.rig.Update(dt, animations.LocomotionInput{
				Speed: speed, ForwardSpeed: forward,
				Airborne: !a.Grounded, VerticalVelocity: a.Velocity.Y,
				Holding: true, AimPitch: a.Pitch,
				FireKick: clampValue(v.fireTtl/0.16, 0, 1),
			})
			local := v.rig.Evaluate(nil)
			v.applyFlinch(local, "ShoulderC", 1.0)
			v.keen.SetLocalPose(local)
		}
		v.keen.SetHeadPitch(clampValue(-a.Pitch, -0.7, 0.7))
		v.keen.Update(dt)
	}
	flash := float32(0)
	if a.Alive && a.HitFlash > 0 {
		flash = clampValue(a.HitFlash/0.16, 0, 1)
	}
	v.keen.SetFlash(flash)
	rot := actorVisualRotation(a)
	model := maths.M4Translate(a.Position.Add(maths.V3(0, offsetY, 0))).
		Mul(maths.M4Rotation(rot)).
		Mul(maths.M4Scale(maths.V3(scale, scale, scale)))
	v.keen.SetTransform(model)
	if v.gun != nil {
		if !a.Alive {
			v.gun.SetTransform(maths.M4Scale(maths.Vec3{}))
		} else if hand, ok := v.keen.BoneModelPosition("HandR"); ok {
			handWorld := model.TransformPoint(hand)
			aim := session.AimDirection(a.Yaw, a.Pitch)
			right := aim.Cross(maths.V3(0, 1, 0))
			if right.LengthSquared() < 1e-6 {
				right = maths.V3(1, 0, 0)
			}
			right = right.Normalize()
			kick := clampValue(v.fireTtl/0.16, 0, 1)
			gunPos := handWorld.Add(aim.Scale(0.10 - 0.07*kick)).Add(right.Scale(-0.035))
			gunRot := QuatFromForward(aim).Mul(maths.QFromAxisAngle(maths.V3(1, 0, 0), -0.16*kick))
			v.gun.SetTransform(maths.M4Translate(gunPos).
				Mul(maths.M4Rotation(gunRot)).
				Mul(maths.M4Scale(maths.V3(0.45, 0.45, 0.45))))
		}
	}
}

func updateVorticonVisual(v *Visual, scale, offsetY, dt float32, lookup func(session.ActorID) *session.Actor) {
	v.tickImpulses(dt)
	a := v.actor
	speed := float32(math.Sqrt(float64(a.Velocity.X*a.Velocity.X + a.Velocity.Z*a.Velocity.Z)))
	if !a.Alive {
		if v.deadFor == 0 {
			v.beginEnemyDeath()
		}
		v.deadFor += dt
		if !v.deadExploded {
			if !v.updateEnemyDeath(v.vorticon, dt) {
				if v.deadFor == dt {
					v.vorticon.ClearLocalPose()
					v.vorticon.SetPaused(false)
					v.vorticon.SetClip("die")
				}
				v.vorticon.Update(dt)
			}
		} else {
			v.vorticon.Update(dt)
		}
	} else {
		v.deadFor = 0
		v.deadExploded = false
		v.explodePending = false
		v.deathReady, v.splatterStarted, v.splatterFor, v.dissolve = false, false, 0, 0
		if v.rig == nil {
			v.vorticon.ClearLocalPose()
			if speed > 0.35 {
				v.vorticon.SetPaused(false)
				v.vorticon.SetClip("walk")
				v.vorticon.SetSpeed(1.6)
			} else {
				v.vorticon.SetPaused(false)
				v.vorticon.SetClip("idle")
				v.vorticon.SetSpeed(1.0)
			}
			v.vorticon.Update(dt)
		} else {
			lookDir, lookTarget, lookWeight := focusLookInput(a, lookup, scale, offsetY)
			v.rig.Update(dt, animations.LocomotionInput{
				Speed: speed, Airborne: !a.Grounded,
				LookDir: lookDir, LookWeight: lookWeight,
				LookTargetLocal: lookTarget, HasLookTarget: lookWeight > 0,
			})
			var base []maths.Transform
			if speed <= 0.25 {
				base = arenaIdleBase(v, dt)
			}
			local := v.rig.Evaluate(base)
			v.applyFlinch(local, "pelvis", 0.6)
			if v.fireTtl > 0 {
				amt := clampValue(v.fireTtl/0.16, 0, 1)
				applyBodyPoseOffset(local, v.rigSkeleton, "spine_02", -0.11*amt, 0, 0, v.rigModelUnits(0.003*amt))
				applyBodyPoseOffset(local, v.rigSkeleton, "upper_arm_r", 0.16*amt, 0, 0, 0)
			}
			v.applyZapConvulsion(local)
			v.vorticon.SetLocalPose(local)
			v.vorticon.Update(dt)
		}
	}
	v.applyZapState(v.vorticon)
	if v.deadExploded {
		v.vorticon.SetTransform(maths.M4Scale(maths.Vec3{}))
	} else {
		rot := actorVisualRotation(a)
		model := maths.M4Translate(a.Position.Add(maths.V3(0, offsetY, 0))).
			Mul(maths.M4Rotation(rot)).
			Mul(maths.M4Scale(maths.V3(scale, scale, scale)))
		v.vorticon.SetTransform(model)
	}
}

func updateGargVisual(v *Visual, p gargVisualParams, dt float32, lookup func(session.ActorID) *session.Actor) {
	v.tickImpulses(dt)
	a := v.actor
	speed := float32(math.Sqrt(float64(a.Velocity.X*a.Velocity.X + a.Velocity.Z*a.Velocity.Z)))
	if !a.Alive {
		if v.deadFor == 0 {
			v.beginEnemyDeath()
		}
		v.deadFor += dt
		if !v.deadExploded {
			if !v.updateEnemyDeath(v.garg, dt) {
				if v.deadFor == dt {
					v.garg.ClearLocalPose()
					v.garg.SetPaused(false)
					v.garg.SetClip("die")
				}
				v.garg.Update(dt)
			}
		} else {
			v.garg.Update(dt)
		}
	} else {
		v.deadFor = 0
		v.deadExploded = false
		v.explodePending = false
		v.deathReady, v.splatterStarted, v.splatterFor, v.dissolve = false, false, 0, 0
		if v.rig == nil {
			v.garg.ClearLocalPose()
			clip := "think"
			switch {
			case a.Charge == session.ChargeWindup:
				clip = "think"
				v.garg.SetSpeed(2.4)
			case a.Charge == session.ChargeDashing:
				clip = "run"
				v.garg.SetSpeed(2.0)
			case speed > 0.4:
				clip = "walk"
				v.garg.SetSpeed(1.6)
			default:
				clip = "think"
				v.garg.SetSpeed(1.0)
			}
			v.garg.SetClip(clip)
			v.garg.Update(dt)
		} else {
			lookDir, lookTarget, lookWeight := focusLookInput(a, lookup, p.scale, p.offsetY)
			v.rig.Update(dt, animations.LocomotionInput{
				Speed: speed, LookDir: lookDir, LookWeight: lookWeight,
				LookTargetLocal: lookTarget, HasLookTarget: lookWeight > 0,
			})
			// Idle keeps the authored think pose as a base; walking lets the
			// procedural body/legs take over completely.
			var base []maths.Transform
			if speed <= 0.25 {
				base = arenaIdleBase(v, dt)
			}
			local := v.rig.Evaluate(base)
			v.applyFlinch(local, "pelvis", 1.2)
			frontSign := actorForwardSign(a.Kind)
			switch a.Charge {
			case session.ChargeWindup:
				// Coil down and forward before the dash.
				applyBodyPoseOffset(local, v.rigSkeleton, "pelvis", 0.16*frontSign, 0, 0, v.rigModelUnits(-0.023))
			case session.ChargeDashing:
				applyBodyPoseOffset(local, v.rigSkeleton, "pelvis", -0.22*frontSign, 0, 0, v.rigModelUnits(-0.004))
			case session.ChargeRecover:
				applyBodyPoseOffset(local, v.rigSkeleton, "pelvis", 0.12*frontSign, 0, 0, v.rigModelUnits(-0.012))
			}
			if v.attackTtl > 0 {
				amt := clampValue(v.attackTtl/0.24, 0, 1)
				applyBodyPoseOffset(local, v.rigSkeleton, "pelvis", -0.18*amt*frontSign, 0, 0, v.rigModelUnits(0.003*amt))
			}
			v.applyGargMouth(local, a, lookup, dt)
			v.applyZapConvulsion(local)
			v.garg.SetLocalPose(local)
			v.garg.Update(dt)
		}
	}
	v.applyZapState(v.garg)
	if v.deadExploded {
		v.garg.SetTransform(maths.M4Scale(maths.Vec3{}))
	} else {
		rot := actorVisualRotation(a)
		model := maths.M4Translate(a.Position.Add(maths.V3(0, p.offsetY, 0))).
			Mul(maths.M4Rotation(rot)).
			Mul(maths.M4Scale(maths.V3(p.scale, p.scale, p.scale)))
		v.garg.SetTransform(model)
	}
}

func ArenaTitle(level *levels.Level, sim *session.Session, human *session.Actor, hud hud.State) string {
	hp := 0
	ammo := 0
	state := ""
	if human != nil {
		hp = human.Health
		ammo = human.Magazine
		if !human.Alive {
			state = fmt.Sprintf(" | DEAD %.1fs", human.RespawnTimer)
		} else if human.Reloading {
			state = " | RELOADING"
		}
	}
	extra := ""
	if hud.LastMessageTTL > 0 && hud.LastMessage != "" {
		extra = " | " + hud.LastMessage
	}
	return fmt.Sprintf("GoKeen Arena | HP %d | Ammo %d | Keen %d : %d Alien%s%s",
		hp, ammo, sim.Score(session.TeamKeen), sim.Score(session.TeamAlien), state, extra)
}

// arenaScoreLabels chooses mode-specific score strip labels.
func arenaScoreLabels(mode levels.Mode) (string, string) {
	switch mode {
	case levels.ModeCampaign:
		return "SCORE", "FOES"
	case levels.ModeCoop:
		return "TEAM", "ALIENS"
	default:
		return "KEENS", "ALIENS"
	}
}

func clampValue(v, lo, hi float32) float32 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clamp01Value(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// QuatFromForward builds a rotation whose local -Z axis points along dir.
func QuatFromForward(dir maths.Vec3) maths.Quat {
	dir = dir.Normalize()
	from := maths.V3(0, 0, -1)
	dot := from.Dot(dir)
	if dot < -0.9999 {
		return maths.QFromAxisAngle(maths.V3(0, 1, 0), maths.Pi)
	}
	axis := from.Cross(dir).Normalize()
	angle := float32(math.Acos(float64(dot)))
	return maths.QFromAxisAngle(axis, angle)
}
