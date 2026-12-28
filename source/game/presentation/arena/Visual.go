package arena

import "gokeen/assets"
import "gokeen/engine/animations"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/renderers/vulkan"
import "gokeen/game/presentation"
import "gokeen/game/presentation/weapon"
import "gokeen/game/session"
import "gokeen/levels"
import "fmt"
import "math"

// handleEvent records short-lived animation impulses for a world actor.
func (v *Visual) handleEvent(ev session.Event, localID session.ActorID) {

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
			if v.keen != nil {
				v.hitTtl = v.keen.ClipDuration(levels.StateHurt)
			}
			if isEnemyActorKind(v.actor.Kind) == true {

				v.zapTTL = 0.24
				v.zapSeed = mixUint64(uint64(ev.Tick)*0x9e3779b97f4a7c15, uint64(ev.Target)*0xbf58476d1ce4e5b9^uint64(ev.Actor))
				v.zapSeedSet = true

			}
			if v.rig != nil && v.rig.HasEyes() {
				v.eyeImpulsePending = true
			}

		}

	case session.EventPlasma:
		if ev.Actor == v.actor.ID {
			v.fireTtl = .16
		}

	case session.EventShot:
		if ev.Actor == v.actor.ID {

			v.fireTtl = 0.16
			if v.actor.Kind == session.KindVorticonGrunt {
				v.fireTtl = .59
			}

		}

	case session.EventVorticonSlash, session.EventVorticonSpit:
		if ev.Actor == v.actor.ID {

			v.attackTtl = .65
			if ev.Type == session.EventVorticonSpit {
				v.attackTtl = .79
			} else if v.actor.Kind == session.KindVorticonNinja {
				v.attackTtl = .46
			}

		}

	case session.EventYorpAttack, session.EventGargBite:
		if ev.Actor == v.actor.ID {
			v.attackTtl = 0.24
		}

	case session.EventRespawn:
		if ev.Actor == v.actor.ID {

			v.hitTtl, v.fireTtl, v.attackTtl = 0, 0, 0
			v.airTime, v.landTTL = 0, 0
			v.keenState = ""
			v.keenBase = nil
			v.reading = keenReading{}
			v.zapTTL, v.zapPhase, v.zapSeed, v.zapSeedSet = 0, 0, 0, false
			v.dissolve, v.mouthOpen = 0, 0
			v.deathReady, v.splatterStarted, v.splatterFor = false, false, 0
			v.deadFor, v.deadExploded, v.explodePending = 0, false, false
			v.eyeImpulsePending = false
			v.robotBeam = 0
			v.robotLastSeen = maths.Vec3{}
			v.robotLastSeenValid = false

		}

	}

}

func (v *Visual) tickImpulses(dt float32) {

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
func (v *Visual) rigModelUnits(meters float32) float32 {

	if (v == nil || v.rig == nil) == false {

		scale := v.rig.Spec().Scale
		if scale > 0 {
			return meters / scale
		} else {
			return meters
		}

	} else {
		return meters
	}

}

// applyFlinch layers a directional hit reaction onto a local pose. dir is in
// world space and converted into the actor's model frame.
func (v *Visual) applyFlinch(local []maths.Transform, bone string, strength float32) {

	if v == nil || v.actor == nil || v.rigSkeleton == nil || v.hitTtl <= 0 {
		return
	}
	amt := clampValue(v.hitTtl/0.24, 0, 1) * strength
	if amt <= 0.001 {
		return
	}
	dir_local := worldToActorLocal(v.actor, v.hitDir)
	pitch := -dir_local.Z * 0.30 * amt * actorForwardSign(v.actor.Kind)
	roll := dir_local.X * 0.32 * amt
	drop_meters := -0.0025 * strength * amt
	if strength > 0.5 {
		drop_meters *= 2
	}
	drop := v.rigModelUnits(drop_meters)
	applyBodyPoseOffset(local, v.rigSkeleton, bone, pitch, 0, roll, drop)

}

func (v *Visual) applyZapState(inst *vulkan.SkinnedInstance) {

	if v == nil || inst == nil {
		return
	}
	zap := float32(0)
	if v.zapTTL > 0 && isEnemyActorKind(v.actor.Kind) {

		k := clampValue(v.zapTTL/0.24, 0, 1)
		flicker := 0.58 + 0.42*float32(math.Sin(float64(v.zapPhase*92.0)+float64(v.zapSeed%97)*0.37))
		zap = clampValue(k*(0.72+0.28*flicker), 0, 1)

	}
	seed := float32(v.zapSeed%997) / 91.0
	inst.SetZap(zap, v.zapPhase*8.5, seed)
	inst.SetDissolve(v.dissolve)
	// Enemies use the cold electric reaction instead of the warm hit flash.
	inst.SetFlash(0)

}

func (v *Visual) applyZapConvulsion(local []maths.Transform) {

	if v == nil || v.rigSkeleton == nil || len(local) == 0 || v.zapTTL <= 0 || isEnemyActorKind(v.actor.Kind) == false {
		return
	}
	amt := clampValue(v.zapTTL/0.24, 0, 1)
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

	} else if v.actor.Kind.IsVorticon() == true {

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
func (v *Visual) gargMouthTarget(a *session.Actor, lookup func(session.ActorID) *session.Actor) float32 {

	if (a == nil || lookup == nil) == false {

		switch a.Charge {

		case session.ChargeWindup:
			dist := float32(0)
			if t := lookup(a.Focus - 1); t != nil && t.Alive {

				d := t.Position.Sub(a.Position)
				dist = float32(math.Sqrt(float64(d.X*d.X + d.Z*d.Z)))

			}
			prox := clampValue(1.0-dist/18.0, 0, 1)
			return clampValue(0.62+0.38*prox, 0, 1)

		case session.ChargeDashing:
			return 1

		case session.ChargeRecover:
			return 0

		}
		if a.Focus != 0 {

			target := lookup(a.Focus - 1)
			if (target == nil || target.Alive == false) == false {

				to := target.Position.Sub(a.Position)
				to.Y = 0
				dist := to.Length()
				if (dist < 0.01 || dist > 10.0) == false {

					speed := float32(math.Sqrt(float64(a.Velocity.X*a.Velocity.X + a.Velocity.Z*a.Velocity.Z)))
					if speed < 0.25 {
						return 0
					} else if a.Velocity.X*to.X+a.Velocity.Z*to.Z <= 0 {
						return 0
					} else {
						return 0.38 * clampValue(1.0-dist/10.0, 0, 1) * clampValue(speed/4.0, 0.35, 1)
					}

				} else {
					return 0
				}

			} else {
				return 0
			}

		} else {
			return 0
		}

	} else {
		return 0
	}

}

func (v *Visual) applyGargMouth(local []maths.Transform, a *session.Actor, lookup func(session.ActorID) *session.Actor, dt float32) {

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
func (v *Visual) beginEnemyDeath() {

	if v == nil || v.actor == nil || v.deathReady {
		return
	}
	seed := v.zapSeed
	if v.zapSeedSet == false || seed == 0 {
		seed = mixUint64(uint64(v.actor.ID), uint64(v.actor.RespawnTimer*997))
	}
	seed = mixUint64(seed, uint64(v.actor.ID)*0x94d049bb133111eb)
	v.deathSeed = seed
	dir_local := v.hitDir
	if dir_local.LengthSquared() < 1e-6 {
		dir_local = maths.V3(0, 0, 1)
	}
	dir_local = worldToActorLocal(v.actor, dir_local)
	d := maths.V3(dir_local.X, 0, dir_local.Z)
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

	} else if v.actor.Kind.IsVorticon() == true {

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
func (v *Visual) updateEnemyDeath(inst *vulkan.SkinnedInstance, dt float32) bool {

	if (v == nil || inst == nil || v.rigSkeleton == nil || v.deathClip == nil) == false {

		if v.deathReady == false {
			v.beginEnemyDeath()
		}
		local := animations.Sample(v.rigSkeleton, v.deathClip, v.deadFor)
		t := clampValue((v.deadFor-v.deathStagger)/v.deathFallDur, 0, 1)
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
		if t > .5 && inst.ClipDuration(levels.StateDead) > 0 {
			// The authored corpse lies toward -Z. Turn it into the impact
			// direction before blending, rather than applying the fall twice.
			dead := inst.SampleClip(levels.StateDead, v.deadFor)
			yaw := float32(math.Atan2(float64(v.deathAxis.Z), float64(-v.deathAxis.X)))
			animations.ApplyModelSpaceOffset(dead, v.rigSkeleton, "root", maths.QFromAxisAngle(maths.V3(0, 1, 0), yaw), maths.V3(0, drop, 0))
			local = animations.BlendLocal(local, dead, 2*t-1)

		}
		v.applyZapConvulsion(local)
		inst.SetLocalPose(local)
		inst.Update(dt)
		if t >= 1 && v.splatterStarted == false {

			v.splatterStarted = true
			v.explodePending = true
			v.splatterFor = 0

		}
		if v.splatterStarted && v.deadExploded == false {

			v.splatterFor += dt
			v.dissolve = clampValue(v.splatterFor/0.17, 0, 1)
			if v.dissolve >= 1 {
				v.deadExploded = true
			}

		}
		return true

	} else {
		return false
	}

}

// Visual owns the mesh/skinned instances and animation state for one actor.
type Visual struct {
	frozenPose         bool
	iceCenter          maths.Vec3
	iceSize            maths.Vec3
	actor              *session.Actor
	yorp               *vulkan.SkinnedInstance
	garg               *vulkan.SkinnedInstance
	robot              *vulkan.SkinnedInstance
	gruntAiming        bool
	robotBeam          float32
	robotLastSeen      maths.Vec3
	robotLastSeenValid bool
	vorticon           *vulkan.SkinnedInstance
	keen               *vulkan.SkinnedInstance
	gun                *vulkan.MeshInstance
	gunModel           maths.Mat4
	gunModelValid      bool
	modelScale         float32
	modelOffsetY       float32
	portalOnly         bool
	rig                *animations.LocomotionRig
	rigSkeleton        *animations.Skeleton
	keenState          string
	keenBase           []maths.Transform
	reading            keenReading
	rigClip            *animations.Clip
	deathClip          *animations.Clip
	rigTime            float32
	deadFor            float32
	dieDuration        float32
	deadExploded       bool
	explodePending     bool

	// Event-driven animation impulses and presentation state.
	hitTtl            float32
	hitDir            maths.Vec3
	fireTtl           float32
	attackTtl         float32
	airTime           float32
	landTTL           float32
	eyeImpulsePending bool
	zapTTL            float32
	zapPhase          float32
	zapSeed           uint64
	zapSeedSet        bool
	dissolve          float32
	mouthOpen         float32
	deathReady        bool
	deathSeed         uint64
	deathAxis         maths.Vec3
	deathStagger      float32
	deathFallDur      float32
	deathBounce       float32
	splatterStarted   bool
	splatterFor       float32
}

// NewVisual creates the rendered actor visual for the actor kind.
func NewVisual(store *assets.Store, renderer *vulkan.Renderer, actor *session.Actor, is_local_portal bool, scales Scales) (*Visual, error) {

	v := &Visual{actor: actor}
	if actor != nil {

		switch actor.Kind {

		case session.KindKeen:
			keen_clips := make(map[string]animations.ClipID)
			// Sit and stand are transitions into/out of the selectable think state.
			for _, state := range append(levels.AssetAnimationStates("keen"), levels.StateSit, levels.StateStand) {
				keen_clips[state] = animations.ClipID("shared/clip/character/keen_" + state)
			}
			inst, err := presentation.AddSkinnedInstance(renderer, store, "shared/mesh/character/keen_skinned", keen_clips)
			if err == nil {

				inst.SetClip(levels.StateWalk)
				inst.SetPaused(true)
				inst.SetPortalOnly(is_local_portal)
				v.keen = inst
				v.modelScale, v.modelOffsetY = scales.KeenScale, scales.KeenOffsetY
				v.portalOnly = is_local_portal
				attachRig(store, v, "shared/mesh/character/keen_skinned", keenRigSpec(scales.KeenScale), "")
				gun_inst, err := presentation.AddMeshInstance(renderer, store, "shared/mesh/item/gun")
				if err == nil {

					gun_inst.SetTransform(maths.M4Scale(maths.Vec3{}))
					gun_inst.SetPortalOnly(is_local_portal)
					v.gun = gun_inst

				} else {
					return nil, fmt.Errorf("arena.NewVisual: Add keen gun visual: %w", err)
				}

			} else {
				return nil, fmt.Errorf("arena.NewVisual: Add keen visual: %w", err)
			}

		case session.KindYorp:
			yorp_clips := make(map[string]animations.ClipID)
			for _, state := range levels.AssetAnimationStates("yorp") {
				yorp_clips[state] = animations.ClipID("shared/clip/enemy/yorp_" + state)
			}
			inst, err := presentation.AddSkinnedInstance(renderer, store, "shared/mesh/enemy/yorp", yorp_clips)
			if err == nil {

				inst.SetClip(levels.StateWalk)
				inst.SetPaused(true)
				v.yorp = inst
				v.dieDuration = alienDeathDuration(store, session.KindYorp)
				attachRig(store, v, "shared/mesh/enemy/yorp", yorpRigSpec(scales.YorpScale), "shared/clip/enemy/yorp_think")

			} else {
				return nil, fmt.Errorf("arena.NewVisual: Add yorp visual: %w", err)
			}

		case session.KindGarg:
			garg_clips := make(map[string]animations.ClipID)
			for _, state := range levels.AssetAnimationStates("garg") {
				garg_clips[state] = animations.ClipID("shared/clip/enemy/garg_" + state)
			}
			inst, err := presentation.AddSkinnedInstance(renderer, store, "shared/mesh/enemy/garg", garg_clips)
			if err == nil {

				inst.SetClip(levels.StateThink)
				v.garg = inst
				v.dieDuration = alienDeathDuration(store, session.KindGarg)
				attachRig(store, v, "shared/mesh/enemy/garg", gargRigSpec(scales.GargScale), "shared/clip/enemy/garg_think")

			} else {
				return nil, fmt.Errorf("arena.NewVisual: Add garg visual: %w", err)
			}

		case session.KindVorticonGuard, session.KindVorticonGrunt, session.KindVorticonNinja, session.KindVorticonWoman, session.KindVorticonElder, session.KindRobot:
			name := actor.Kind.String()
			mesh := assets.MeshID("shared/mesh/enemy/" + name)
			clips := make(map[string]animations.ClipID)
			for _, state := range levels.AssetAnimationStates(name) {
				clips[state] = animations.ClipID("shared/clip/enemy/" + name + "_" + state)
			}
			inst, err := presentation.AddSkinnedInstance(renderer, store, mesh, clips)
			if err == nil {

				inst.SetClip(levels.StateIdle)
				if actor.Kind == session.KindRobot {

					v.robot = inst
					v.modelScale, v.modelOffsetY = scales.RobotScale, scales.RobotOffset
					break

				}
				v.vorticon = inst
				v.modelScale, v.modelOffsetY = scales.VorticonScale, scales.VorticonOffset
				spec := vorticonRigSpec(scales.VorticonScale)
				spec.Name = name
				v.dieDuration = alienDeathDuration(store, actor.Kind)
				attachRig(store, v, mesh, spec, "")

			} else {
				return nil, fmt.Errorf("arena.NewVisual: Add %s visual: %w", name, err)
			}

		}
		return v, nil

	} else {
		return v, nil
	}

}

// SetActor points the visual at a replicated actor copy.
func (v *Visual) SetActor(actor *session.Actor) {
	if v != nil {
		v.actor = actor
	}
}

// ActorRef returns the actor currently driven by this visual.
func (v *Visual) ActorRef() *session.Actor {

	if v == nil {
		return nil
	}
	return v.actor

}

// SetPortalOnly updates local first-person portal-only visibility.
func (v *Visual) SetPortalOnly(is_portal_only bool) {

	if v == nil {
		return
	}
	v.portalOnly = is_portal_only
	if v.keen != nil {
		v.keen.SetPortalOnly(is_portal_only)
	}
	if v.gun != nil {
		v.gun.SetPortalOnly(is_portal_only)
	}

}

// IsPortalOnly reports whether the visual is hidden in the main pass.
func (v *Visual) IsPortalOnly() bool {
	return v != nil && v.portalOnly
}

// HandleEvent applies a gameplay event to the visual animation state.
func (v *Visual) HandleEvent(ev session.Event, localID session.ActorID) {
	v.handleEvent(ev, localID)
}

// TakeExplosion consumes the deferred death-gore flag.
func (v *Visual) TakeExplosion() bool {

	if (v == nil || v.explodePending == false) == false {

		v.explodePending = false
		return v.actor == nil || v.actor.Effect.Kind != session.EffectBite

	} else {
		return false
	}

}

func (v *Visual) actorModel() maths.Mat4 {
	return maths.M4Translate(v.actor.Position.Add(maths.V3(0, v.modelOffsetY, 0))).
		Mul(maths.M4Rotation(actorVisualRotation(v.actor))).
		Mul(maths.M4Scale(maths.V3(v.modelScale, v.modelScale, v.modelScale)))
}

func (v *Visual) skinnedMuzzle(inst *vulkan.SkinnedInstance, bone string, bind maths.Vec3) (maths.Vec3, bool) {

	if inst == nil {
		return maths.Vec3{}, false
	} else {

		skin, ok := inst.SkinTransform(bone)
		if ok == true {
			return v.actorModel().TransformPoint(skin.TransformPoint(bind)), true
		} else {
			return maths.Vec3{}, false
		}

	}

}

// KeenGunModel returns the world transform of Keen's currently placed pistol.
// The first-person overlay uses it directly so both views show the same gun.
func (v *Visual) KeenGunModel() (maths.Mat4, bool) {

	if v == nil || v.actor == nil || v.actor.Kind != session.KindKeen || v.actor.Alive == false || v.gunModelValid == false {
		return maths.Mat4{}, false
	} else {
		return v.gunModel, true
	}

}

// MuzzlePosition returns the current world-space barrel tip for this actor.
func (v *Visual) MuzzlePosition() (maths.Vec3, bool) {

	if v != nil && v.actor != nil {
		switch v.actor.Kind {

		case session.KindKeen:
			if v.gunModelValid == true {
				return weapon.GunMuzzle(v.gunModel), true
			}

		case session.KindVorticonGrunt:
			return v.skinnedMuzzle(v.vorticon, "weapon_r", vorticonMuzzleBind)

		case session.KindRobot:
			return v.skinnedMuzzle(v.robot, "cannon", robotMuzzleBind)

		}
	}
	return maths.Vec3{}, false

}

// airState starts recovery only on actual airborne-to-ground transitions.
func (v *Visual) airState(dt, duration float32) string {

	if v.actor.Grounded == false {

		v.airTime += dt
		v.landTTL = 0
		return levels.StateJump

	}
	if v.airTime > 0 {

		v.airTime = 0
		v.landTTL = duration

	}
	if v.landTTL > 0 {
		v.landTTL -= dt
	}
	if v.landTTL > 0 {
		return levels.StateLand
	} else {
		return ""
	}

}

// NoteKeenInput also catches movement against walls and short taps that
// never produce a visible change in velocity.
func (v *Visual) NoteKeenInput(cmd session.Command) {
	if v != nil && (cmd.Forward != 0 || cmd.Strafe != 0 || cmd.Climb != 0 || cmd.Jump || cmd.Fire || cmd.Reload) {
		v.reading.input = true
	}
}

// KeenGunWeight also drives the first-person viewmodel during holster/draw.
func (v *Visual) KeenGunWeight() float32 {

	if v == nil {
		return 1
	}
	if v.actor != nil && (v.actor.SpecialActive || v.actor.Dodge.Remaining > 0) {
		return 0
	} else {
		return 1 - animations.SmoothStep(v.reading.fold/.22)
	}

}

func (v *Visual) blendReading(local []maths.Transform, speed, dt float32) []maths.Transform {

	r, a := &v.reading, v.actor
	sit, stand := v.keen.ClipDuration(levels.StateSit), v.keen.ClipDuration(levels.StateStand)
	if sit <= 0 || stand <= 0 {
		return local
	} else {

		is_active := speed > .1 || a.Reloading || a.FireCooldown > 0 || r.yaw != a.Yaw || r.pitch != a.Pitch
		r.yaw, r.pitch = a.Yaw, a.Pitch
		// A shot, hit or jump needs its active pose immediately.
		if a.Grounded == true && v.fireTtl <= 0 && v.hitTtl <= 0 && a.AlertTimer <= 0 {

			r.advance(dt, is_active, sit, stand)
			if r.state != "" {

				seconds := r.elapsed
				switch r.state {

				case levels.StateSit:
					seconds = r.fold * sit

				case levels.StateStand:
					seconds = (1 - r.fold) * stand

				}
				pose := v.keen.SampleClip(r.state, seconds)
				if r.state == levels.StateStand && r.elapsed > 0 && r.fold > .8 {
					// Blend out the exact head/page pose that was interrupted.
					pose = animations.BlendLocal(pose, v.keen.SampleClip(levels.StateThink, r.elapsed), animations.SmoothStep((r.fold-.8)/.2))
				}
				weight := animations.SmoothStep(r.fold / .28)
				if weight == 1 {
					return pose
				} else {
					return animations.BlendLocal(local, pose, weight)
				}

			} else {
				return local
			}

		} else {

			*r = keenReading{yaw: a.Yaw, pitch: a.Pitch}
			return local

		}

	}

}

func (v *Visual) applyGargPose(local, scan []maths.Transform, lookup func(session.ActorID) *session.Actor, dt float32) {
	// Keep the two authored sway tracks on one uninterrupted clock across
	// gait changes, windup and ledge drops. Each pupil aims independently.
	if len(scan) > 0 && len(scan) == len(local) {
		for _, name := range []string{"eye_l_02", "eye_r_02"} {
			if i := animations.BoneIndex(v.rigSkeleton, name); i >= 0 {
				local[i].Rotation = scan[i].Rotation
			}
		}
	}
	v.applyFlinch(local, "pelvis", 1.2)
	v.applyGargMouth(local, v.actor, lookup, dt)
	v.applyZapConvulsion(local)
	v.rig.ApplyEyes(local)
	v.garg.SetLocalPose(local)
	v.garg.Update(dt)

}

func (v *Visual) placeKeenGun(model maths.Mat4, is_visible, is_guarding bool) {

	a := v.actor
	v.gunModelValid = false
	if v.gun != nil {

		weight := v.KeenGunWeight()
		if is_visible == false || weight == 0 {
			v.gun.SetTransform(maths.M4Scale(maths.Vec3{}))
		} else if skin, ok := v.keen.SkinTransform("HandR"); ok == true {

			hand := skin.TransformPoint(keenHandGripBind)
			if is_guarding == true {
				// Invert the normal grip alignment: the wrist drives the gun.
				skin[12], skin[13], skin[14] = 0, 0, 0
				v.gunModel = maths.M4Translate(model.TransformPoint(hand)).
					Mul(maths.M4Rotation(actorVisualRotation(a))).
					Mul(skin).
					Mul(maths.M4Rotation(keenBindToGun.Conjugate())).
					Mul(maths.M4Scale(maths.V3(keenGunScale, keenGunScale, keenGunScale))).
					Mul(maths.M4Translate(keenGunGripLocal.Scale(-1)))
				v.gunModelValid = true
				v.gun.SetTransform(v.gunModel)
				return

			}
			aim := session.AimDirection(a.Yaw, a.Pitch)
			kick := clampValue(v.fireTtl/0.16, 0, 1)
			grip_world := model.TransformPoint(hand)
			gun_rot := QuatFromForward(aim).Mul(maths.QFromAxisAngle(maths.V3(1, 0, 0), -0.16*kick))
			// Follow the hand down, then tuck the barrel into the holster.
			// Reverse the same path when Keen draws the gun on standing.
			scale := keenGunScale
			if weight < 1 {

				down := maths.QFromAxisAngle(maths.V3(0, 1, 0), -a.Yaw).
					Mul(maths.QFromAxisAngle(maths.V3(1, 0, 0), -math.Pi/2))
				gun_rot = down.Slerp(gun_rot, weight)
				if hip, ok := v.keen.BoneModelPosition("Holster"); ok == true {
					grip_world = model.TransformPoint(hip).Lerp(grip_world, min(1, weight*2))
				}
				scale *= animations.SmoothStep(weight * 4)

			}
			gun_pos := grip_world.Sub(gun_rot.Rotate(keenGunGripLocal.Scale(scale)))
			v.gunModel = maths.M4Translate(gun_pos).
				Mul(maths.M4Rotation(gun_rot)).
				Mul(maths.M4Scale(maths.V3(scale, scale, scale)))
			v.gunModelValid = true
			v.gun.SetTransform(v.gunModel)

		}

	}

}

// Melee hits can occur before the leap or landing recovery has finished.
func (v *Visual) applyYorpPose(local []maths.Transform, dt float32) {

	v.applyFlinch(local, "pelvis", 0.9)
	if v.attackTtl > 0 && v.rigSkeleton != nil {

		amt := clampValue(v.attackTtl/0.24, 0, 1)
		applyBodyPoseOffset(local, v.rigSkeleton, "pelvis", 0.22*amt*actorForwardSign(v.actor.Kind), 0, 0, v.rigModelUnits(-0.015*amt))

	}
	v.applyZapConvulsion(local)
	v.yorp.SetLocalPose(local)
	v.yorp.Update(dt)

}

func (v *Visual) hazardSkin() *vulkan.SkinnedInstance {

	for _, skin := range []*vulkan.SkinnedInstance{v.keen, v.garg, v.yorp, v.robot, v.vorticon} {
		if skin != nil {
			return skin
		}
	}
	return nil

}

func (v *Visual) encloseIce(points []maths.Vec3) {

	a := v.actor
	p := a.Profile()
	radius := p.Radius + .2
	low := a.Position.Sub(maths.V3(radius, .02, radius))
	high := a.Position.Add(maths.V3(radius, p.Height+.24, radius))
	for _, point := range points {

		low = maths.V3(min(low.X, point.X-.19), min(low.Y, point.Y-.04), min(low.Z, point.Z-.19))
		high = maths.V3(max(high.X, point.X+.19), max(high.Y, point.Y+.24), max(high.Z, point.Z+.19))

	}
	v.iceCenter = low.Add(high).Scale(.5)
	v.iceSize = high.Sub(low)

}
