package arena

import maths "gokeen/engine/mathematics"
import "gokeen/engine/renderers/vulkan"
import "gokeen/game/presentation/weapon"
import "gokeen/game/session"

// Barrel tips in bind space. Blender (X, -Y, Z) maps to engine (X, Z, -Y)
// before the actor's yaw/offset and mesh scale are applied.
var (
	vorticonMuzzleBind = maths.V3(-0.36, 1.238, 0.72)
	robotMuzzleBind    = maths.V3(-0.339, 1.12, 0.72)
)

// MuzzleResolver finds the world-space gun origin for a firing actor.
// World effects use the actual placed weapon even for the local player, so
// shots seen through portals match the visible character and pistol.
type MuzzleResolver struct {
	VisualOf func(session.ActorID) *Visual
}

// Resolve returns the muzzle origin for a shot or plasma bolt.
func (r MuzzleResolver) Resolve(ev session.Event) (maths.Vec3, bool) {
	if r.VisualOf != nil {
		if v := r.VisualOf(ev.Actor); v != nil {
			return v.MuzzlePosition()
		}
	}
	return maths.Vec3{}, false
}

func (v *Visual) actorModel() maths.Mat4 {
	return maths.M4Translate(v.actor.Position.Add(maths.V3(0, v.modelOffsetY, 0))).
		Mul(maths.M4Rotation(actorVisualRotation(v.actor))).
		Mul(maths.M4Scale(maths.V3(v.modelScale, v.modelScale, v.modelScale)))
}

func (v *Visual) skinnedMuzzle(inst *vulkan.SkinnedInstance, bone string, bind maths.Vec3) (maths.Vec3, bool) {
	if inst == nil {
		return maths.Vec3{}, false
	}
	skin, ok := inst.SkinTransform(bone)
	if !ok {
		return maths.Vec3{}, false
	}
	return v.actorModel().TransformPoint(skin.TransformPoint(bind)), true
}

// KeenGunModel returns the world transform of Keen's currently placed pistol.
// The first-person overlay uses it directly so both views show the same gun.
func (v *Visual) KeenGunModel() (maths.Mat4, bool) {
	if v == nil || v.actor == nil || v.actor.Kind != session.KindKeen || !v.actor.Alive || !v.gunModelValid {
		return maths.Mat4{}, false
	}
	return v.gunModel, true
}

// MuzzlePosition returns the current world-space barrel tip for this actor.
func (v *Visual) MuzzlePosition() (maths.Vec3, bool) {
	if v == nil || v.actor == nil {
		return maths.Vec3{}, false
	}
	switch v.actor.Kind {
	case session.KindKeen:
		if v.gunModelValid {
			return weapon.GunMuzzle(v.gunModel), true
		}
	case session.KindVorticonGrunt:
		return v.skinnedMuzzle(v.vorticon, "weapon_r", vorticonMuzzleBind)
	case session.KindRobot:
		return v.skinnedMuzzle(v.robot, "cannon", robotMuzzleBind)
	}
	return maths.Vec3{}, false
}
