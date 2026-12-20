package main

import (
	"gokeen/assets"
	"gokeen/engine/animations"
	maths "gokeen/engine/mathematics"
	"gokeen/gameplay/session"
)

// actorVisualYawOffset aligns each mesh's authored forward axis with the
// actor's gameplay forward (-Z at yaw 0). Keen is authored facing -Z; the
// legacy Yorp and Garg meshes are authored facing +Z.
func actorVisualYawOffset(kind session.ActorKind) float32 {
	switch kind {
	case session.KindYorp, session.KindGarg:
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
}

func applyBodyPoseOffset(local []maths.Transform, sk *animations.Skeleton, bone string, pitch, yaw, roll, drop float32) {
	if len(local) == 0 || sk == nil {
		return
	}
	idx := animations.BoneIndex(sk, bone)
	if idx < 0 || idx >= len(local) {
		return
	}
	if pitch != 0 || yaw != 0 || roll != 0 {
		delta := maths.QFromEuler(pitch, yaw, roll)
		local[idx].Rotation = delta.Mul(local[idx].Rotation).Normalize()
	}
	if drop != 0 {
		local[idx].Position = local[idx].Position.Add(maths.V3(0, drop, 0))
	}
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
	drop := -0.06 * strength * amt
	if strength > 0.5 {
		drop *= 2
	}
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
