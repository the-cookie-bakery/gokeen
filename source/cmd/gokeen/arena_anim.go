package main

import (
	"math"

	"gokeen/assets"
	"gokeen/engine/animations"
	maths "gokeen/engine/mathematics"
	"gokeen/engine/renderers/vulkan"
	"gokeen/gameplay/session"
)

// actorVisualYawOffset aligns each mesh's authored forward axis with the
// actor's gameplay forward (-Z at yaw 0). Keen is authored facing -Z; the
// legacy Yorp and Garg meshes are authored facing +Z.
func actorVisualYawOffset(kind session.ActorKind) float32 {
	switch kind {
	case session.KindYorp, session.KindGarg, session.KindVorticon:
		return maths.Pi
	default:
		return 0
	}
}

// actorForwardSign returns +1 when the mesh front is -Z and -1 when it is +Z.
func actorForwardSign(kind session.ActorKind) float32 {
	if actorVisualYawOffset(kind) != 0 {
		return -1
	}
	return 1
}

// actorVisualRotation returns the model-space to world-space rotation for an
// actor visual.
func actorVisualRotation(a *session.Actor) maths.Quat {
	return maths.QFromAxisAngle(maths.V3(0, 1, 0), -a.Yaw+actorVisualYawOffset(a.Kind))
}

// worldToActorLocal rotates a world direction into the actor's visual model
// frame.
func worldToActorLocal(a *session.Actor, dir maths.Vec3) maths.Vec3 {
	return maths.QFromAxisAngle(maths.V3(0, 1, 0), a.Yaw-actorVisualYawOffset(a.Kind)).Rotate(dir)
}

// handleEvent records short-lived animation impulses for a world actor.
func (v *arenaVisual) handleEvent(ev session.Event, localID session.ActorID) {
	if v == nil || v.actor == nil {
		return
	}
	switch ev.Type {
	case session.EventHit:
		if ev.Target == v.actor.ID {
			dir := ev.Direction
			if dir.LengthSquared() < 1e-6 {
				dir = ev.Normal
			}
			if dir.LengthSquared() > 1e-6 {
				dir = dir.Normalize()
			}
			v.hitDir = dir
			v.hitTtl = 0.24
			if isEnemyActorKind(v.actor.Kind) {
				v.zapTTL = 0.24
				v.zapSeed = mixUint64(uint64(ev.Tick)*0x9e3779b97f4a7c15, uint64(ev.Target)*0xbf58476d1ce4e5b9^uint64(ev.Actor))
				v.zapSeedSet = true
			}
			if v.rig != nil && v.rig.HasEyes() {
				v.eyeImpulsePending = true
			}
		}
	case session.EventShot:
		if ev.Actor == v.actor.ID && ev.Actor != localID {
			v.fireTtl = 0.16
		}
	case session.EventYorpAttack, session.EventGargBite:
		if ev.Actor == v.actor.ID {
			v.attackTtl = 0.24
		}
	case session.EventRespawn:
		if ev.Actor == v.actor.ID {
			v.hitTtl, v.fireTtl, v.attackTtl = 0, 0, 0
			v.zapTTL, v.zapPhase, v.zapSeed, v.zapSeedSet = 0, 0, 0, false
			v.dissolve, v.mouthOpen = 0, 0
			v.deathReady, v.splatterStarted, v.splatterFor = false, false, 0
			v.deadFor, v.deadExploded, v.explodePending = 0, false, false
			v.eyeImpulsePending = false
		}
	}
}

func (v *arenaVisual) tickImpulses(dt float32) {
	if v == nil {
		return
	}
	if v.hitTtl > 0 {
		v.hitTtl -= dt
		if v.hitTtl < 0 {
			v.hitTtl = 0
		}
	}
	if v.fireTtl > 0 {
		v.fireTtl -= dt
		if v.fireTtl < 0 {
			v.fireTtl = 0
		}
	}
	if v.attackTtl > 0 {
		v.attackTtl -= dt
		if v.attackTtl < 0 {
			v.attackTtl = 0
		}
	}
	if v.zapTTL > 0 {
		v.zapTTL -= dt
		if v.zapTTL < 0 {
			v.zapTTL = 0
		}
	}
	v.zapPhase += dt
}

// rigModelUnits converts a desired world-space offset in metres into the
// rig's model units. Procedural body offsets are in model units and get
// multiplied by the actor's model-to-world scale when rendered.
func (v *arenaVisual) rigModelUnits(meters float32) float32 {
	if v == nil || v.rig == nil {
		return meters
	}
	scale := v.rig.Spec().Scale
	if scale <= 0 {
		return meters
	}
	return meters / scale
}

func applyBodyPoseOffset(local []maths.Transform, sk *animations.Skeleton, bone string, pitch, yaw, roll, drop float32) {
	delta := maths.QIdentity()
	if pitch != 0 || yaw != 0 || roll != 0 {
		delta = maths.QFromEuler(pitch, yaw, roll)
	}
	animations.ApplyModelSpaceOffset(local, sk, bone, delta, maths.V3(0, drop, 0))
}

// applyFlinch layers a directional hit reaction onto a local pose. dir is in
// world space and converted into the actor's model frame.
func (v *arenaVisual) applyFlinch(local []maths.Transform, bone string, strength float32) {
	if v == nil || v.actor == nil || v.rigSkeleton == nil || v.hitTtl <= 0 {
		return
	}
	amt := clamp(v.hitTtl/0.24, 0, 1) * strength
	if amt <= 0.001 {
		return
	}
	dirLocal := worldToActorLocal(v.actor, v.hitDir)
	pitch := -dirLocal.Z * 0.30 * amt * actorForwardSign(v.actor.Kind)
	roll := dirLocal.X * 0.32 * amt
	dropMeters := -0.0025 * strength * amt
	if strength > 0.5 {
		dropMeters *= 2
	}
	drop := v.rigModelUnits(dropMeters)
	applyBodyPoseOffset(local, v.rigSkeleton, bone, pitch, 0, roll, drop)
}

// focusLookInput converts an actor's authoritative focus target into a
// model-space gaze direction and exact model-local target point for its rig.
// The target point accounts for the actor's visual scale and vertical offset.
func focusLookInput(a *session.Actor, lookup func(session.ActorID) *session.Actor, scale, offsetY float32) (maths.Vec3, maths.Vec3, float32) {
	if a == nil || a.Focus == 0 || lookup == nil {
		return maths.Vec3{}, maths.Vec3{}, 0
	}
	target := lookup(a.Focus)
	if target == nil || !target.Alive {
		return maths.Vec3{}, maths.Vec3{}, 0
	}
	origin := a.Eye()
	point := target.FocusPoint()
	dir := point.Sub(origin)
	if dir.LengthSquared() < 1e-6 {
		return maths.Vec3{}, maths.Vec3{}, 0
	}
	dir = dir.Normalize()
	localDir := worldToActorLocal(a, dir)
	if scale <= 0 {
		scale = 1
	}
	targetLocal := worldToActorLocal(a, point.Sub(a.Position.Add(maths.V3(0, offsetY, 0)))).Scale(1 / scale)
	return localDir, targetLocal, 1
}

func isEnemyActorKind(kind session.ActorKind) bool {
	return kind == session.KindYorp || kind == session.KindGarg || kind == session.KindVorticon
}

func mixUint64(a, b uint64) uint64 {
	x := a ^ b ^ 0x9e3779b97f4a7c15
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	x ^= x >> 31
	return x
}

func (v *arenaVisual) applyZapState(inst *vulkan.SkinnedInstance) {
	if v == nil || inst == nil {
		return
	}
	zap := float32(0)
	if v.zapTTL > 0 && isEnemyActorKind(v.actor.Kind) {
		k := clamp(v.zapTTL/0.24, 0, 1)
		flicker := 0.58 + 0.42*float32(math.Sin(float64(v.zapPhase*92.0)+float64(v.zapSeed%97)*0.37))
		zap = clamp(k*(0.72+0.28*flicker), 0, 1)
	}
	seed := float32(v.zapSeed%997) / 91.0
	inst.SetZap(zap, v.zapPhase*8.5, seed)
	inst.SetDissolve(v.dissolve)
	// Enemies use the cold electric reaction instead of the warm hit flash.
	inst.SetFlash(0)
}

func (v *arenaVisual) applyZapConvulsion(local []maths.Transform) {
	if v == nil || v.rigSkeleton == nil || len(local) == 0 || v.zapTTL <= 0 || !isEnemyActorKind(v.actor.Kind) {
		return
	}
	amt := clamp(v.zapTTL/0.24, 0, 1)
	seed := float64(v.zapSeed%1009) * 0.013
	t := float64(v.zapPhase)
	j1 := float32(math.Sin(t*83.0 + seed))
	j2 := float32(math.Sin(t*61.0 + seed*1.7))
	j3 := float32(math.Sin(t*107.0 + seed*2.3))
	apply := func(bone string, pitch, yaw, roll float32) {
		if animations.BoneIndex(v.rigSkeleton, bone) < 0 {
			return
		}
		animations.ApplyModelSpaceOffset(local, v.rigSkeleton, bone, maths.QFromEuler(pitch, yaw, roll), maths.Vec3{})
	}
	apply("pelvis", 0.045*amt*j1, 0, 0.055*amt*j2)
	if v.actor.Kind == session.KindGarg {
		apply("spine", 0.055*amt*j2, 0, 0.040*amt*j1)
		apply("eye_l_01", 0.085*amt*j3, 0, 0.07*amt*j1)
		apply("eye_r_01", -0.075*amt*j2, 0, 0.065*amt*j3)
		apply("jaw", 0.060*amt*j3, 0, 0)
	} else if v.actor.Kind == session.KindVorticon {
		apply("spine_01", 0.050*amt*j2, 0, 0.045*amt*j1)
		apply("spine_02", 0.040*amt*j3, 0, 0.035*amt*j2)
		apply("head", 0.075*amt*j3, 0.065*amt*j1, 0.060*amt*j2)
		apply("upper_arm_l", 0.080*amt*j1, 0, 0.070*amt*j3)
		apply("upper_arm_r", 0.065*amt*j2, 0, 0.075*amt*j1)
	} else {
		apply("neck_01", 0.060*amt*j2, 0, 0.070*amt*j1)
		apply("neck_02", 0.055*amt*j3, 0, 0.060*amt*j2)
		apply("head", 0.070*amt*j1, 0.055*amt*j2, 0.050*amt*j3)
		apply("eye", 0.080*amt*j3, 0, 0.060*amt*j1)
	}
}

// gargMouthTarget returns the desired jaw opening in [0,1] for the current
// focus and charge state. Garg bares its teeth while closing on a nearby
// focused Keen and opens wide during the dash, then snaps shut in recovery.
func (v *arenaVisual) gargMouthTarget(a *session.Actor, lookup func(session.ActorID) *session.Actor) float32 {
	if a == nil || lookup == nil {
		return 0
	}
	switch a.Charge {
	case session.ChargeWindup:
		dist := float32(0)
		if t := lookup(a.Focus); t != nil && t.Alive {
			d := t.Position.Sub(a.Position)
			dist = float32(math.Sqrt(float64(d.X*d.X + d.Z*d.Z)))
		}
		prox := clamp(1.0-dist/18.0, 0, 1)
		return clamp(0.62+0.38*prox, 0, 1)
	case session.ChargeDashing:
		return 1
	case session.ChargeRecover:
		return 0
	}
	if a.Focus == 0 {
		return 0
	}
	target := lookup(a.Focus)
	if target == nil || !target.Alive {
		return 0
	}
	to := target.Position.Sub(a.Position)
	to.Y = 0
	dist := to.Length()
	if dist < 0.01 || dist > 10.0 {
		return 0
	}
	speed := float32(math.Sqrt(float64(a.Velocity.X*a.Velocity.X + a.Velocity.Z*a.Velocity.Z)))
	if speed < 0.25 {
		return 0
	}
	// Only while actually approaching the focused target.
	if a.Velocity.X*to.X+a.Velocity.Z*to.Z <= 0 {
		return 0
	}
	return 0.38 * clamp(1.0-dist/10.0, 0, 1) * clamp(speed/4.0, 0.35, 1)
}

func (v *arenaVisual) applyGargMouth(local []maths.Transform, a *session.Actor, lookup func(session.ActorID) *session.Actor, dt float32) {
	if v == nil || v.rigSkeleton == nil || len(local) == 0 || a == nil || a.Kind != session.KindGarg {
		return
	}
	target := v.gargMouthTarget(a, lookup)
	k := 1 - float32(math.Exp(-13*float64(dt)))
	v.mouthOpen += (target - v.mouthOpen) * k
	if v.mouthOpen < 0.001 {
		v.mouthOpen = 0
		return
	}
	open := v.mouthOpen
	// Positive X rotation drops the lower jaw around its rear hinge.
	if animations.BoneIndex(v.rigSkeleton, "jaw") >= 0 {
		animations.ApplyModelSpaceOffset(local, v.rigSkeleton, "jaw", maths.QFromAxisAngle(maths.V3(1, 0, 0), 0.52*open), maths.Vec3{})
	}
	if animations.BoneIndex(v.rigSkeleton, "tongue_01") >= 0 {
		animations.ApplyModelSpaceOffset(local, v.rigSkeleton, "tongue_01", maths.QFromAxisAngle(maths.V3(1, 0, 0), -0.16*open), maths.Vec3{})
	}
	if animations.BoneIndex(v.rigSkeleton, "tongue_02") >= 0 {
		animations.ApplyModelSpaceOffset(local, v.rigSkeleton, "tongue_02", maths.QFromAxisAngle(maths.V3(1, 0, 0), -0.10*open), maths.Vec3{})
	}
}

// beginEnemyDeath seeds the physical collapse direction and timing from the
// recorded hit and a stable per-hit seed.
func (v *arenaVisual) beginEnemyDeath() {
	if v == nil || v.actor == nil || v.deathReady {
		return
	}
	seed := v.zapSeed
	if !v.zapSeedSet || seed == 0 {
		seed = mixUint64(uint64(v.actor.ID), uint64(v.actor.RespawnTimer*997))
	}
	seed = mixUint64(seed, uint64(v.actor.ID)*0x94d049bb133111eb)
	v.deathSeed = seed
	dirLocal := v.hitDir
	if dirLocal.LengthSquared() < 1e-6 {
		dirLocal = maths.V3(0, 0, 1)
	}
	dirLocal = worldToActorLocal(v.actor, dirLocal)
	d := maths.V3(dirLocal.X, 0, dirLocal.Z)
	if d.LengthSquared() < 1e-5 {
		angle := float32(seed%360) * maths.DegToRad
		d = maths.V3(float32(math.Sin(float64(angle))), 0, float32(math.Cos(float64(angle))))
	}
	d = d.Normalize()
	// Small seeded angular variance so repeated hits from the same side still
	// stumble and topple differently.
	jitter := (float32((seed>>12)%1000)/1000.0 - 0.5) * 0.55
	d = maths.QFromAxisAngle(maths.V3(0, 1, 0), jitter).Rotate(d).Normalize()
	axis := maths.V3(d.Z, 0, -d.X)
	if axis.LengthSquared() < 1e-5 {
		axis = maths.V3(1, 0, 0)
	}
	v.deathAxis = axis.Normalize()
	r1 := float32((seed>>24)%1000) / 1000.0
	r2 := float32((seed>>36)%1000) / 1000.0
	v.deathStagger = 0.20 + 0.07*r1
	v.deathFallDur = 0.46 + 0.15*r2
	if v.actor.Kind == session.KindGarg {
		v.deathStagger = 0.24 + 0.08*r1
		v.deathFallDur = 0.55 + 0.16*r2
	} else if v.actor.Kind == session.KindVorticon {
		v.deathStagger = 0.18 + 0.07*r1
		v.deathFallDur = 0.50 + 0.14*r2
	}
	v.deathBounce = 0.018 + 0.014*r1
	v.deathReady = true
	v.mouthOpen = 0
}

// updateEnemyDeath advances the stumble clip and overlays a gravity-driven
// root rotation to the floor. Once the body lands it queues the splatter and
// dissolves the corpse while the blood burst/pool expands.
func (v *arenaVisual) updateEnemyDeath(inst *vulkan.SkinnedInstance, dt float32) bool {
	if v == nil || inst == nil || v.rigSkeleton == nil || v.deathClip == nil {
		return false
	}
	if !v.deathReady {
		v.beginEnemyDeath()
	}
	local := animations.Sample(v.rigSkeleton, v.deathClip, v.deadFor)
	t := clamp((v.deadFor-v.deathStagger)/v.deathFallDur, 0, 1)
	fall := t * t // gravity-like acceleration
	angle := 1.44 * fall
	drop := float32(0)
	if t >= 1 {
		// Tiny settle bounce after the body reaches the floor.
		elapsed := v.deadFor - (v.deathStagger + v.deathFallDur)
		if elapsed > 0 && elapsed < 0.22 {
			u := elapsed / 0.22
			drop = v.deathBounce * float32(math.Sin(float64(math.Pi*u))) * (1 - u)
		}
	}
	animations.ApplyModelSpaceOffset(local, v.rigSkeleton, "root", maths.QFromAxisAngle(v.deathAxis, angle), maths.V3(0, drop, 0))
	v.applyZapConvulsion(local)
	inst.SetLocalPose(local)
	inst.Update(dt)
	if t >= 1 && !v.splatterStarted {
		v.splatterStarted = true
		v.explodePending = true
		v.splatterFor = 0
	}
	if v.splatterStarted && !v.deadExploded {
		v.splatterFor += dt
		v.dissolve = clamp(v.splatterFor/0.17, 0, 1)
		if v.dissolve >= 1 {
			v.deadExploded = true
		}
	}
	return true
}

func alienDeathDuration(store *assets.Store, kind session.ActorKind) float32 {
	id := animations.ClipID("shared/clip/enemy/yorp_die")
	if kind == session.KindGarg {
		id = "shared/clip/enemy/garg_die"
	}
	if store != nil {
		if clip, err := store.Clip(id); err == nil && clip.Duration > 0 {
			return clip.Duration
		}
	}
	return 0.333
}
