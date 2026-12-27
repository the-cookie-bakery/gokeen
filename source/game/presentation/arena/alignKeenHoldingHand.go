package arena

import "gokeen/engine/animations"
import maths "gokeen/engine/mathematics"
import "gokeen/game/session"
import "math"

// alignKeenHoldingHand rotates the right wrist so the curled fist wraps the
// pistol grip, whose handle is tilted slightly forward in the aim frame.
func alignKeenHoldingHand(local []maths.Transform, sk *animations.Skeleton, actor *session.Actor, aim maths.Vec3, kick float32) {

	if len(local) == 0 || sk == nil || actor == nil {
		return
	}
	wrist := animations.BoneIndex(sk, "WristR")
	hand := animations.BoneIndex(sk, "HandR")
	if wrist < 0 || hand < 0 || len(local) != len(sk.Bones) {
		return
	}
	// Match both grip and trigger directions. A single-axis correction leaves
	// the fingers free to roll through the pistol during the walking cycle.
	gun_rot := QuatFromForward(aim).Mul(maths.QFromAxisAngle(maths.V3(1, 0, 0), -0.16*kick))
	// Bind fingers point down (-Y), with the index toward +Z. The gun
	// points along -Z, with the sight toward +Y.
	bind_to_gun := maths.QFromAxisAngle(maths.V3(0, 1, 0), math.Pi).
		Mul(maths.QFromAxisAngle(maths.V3(1, 0, 0), -math.Pi/2))
	desired := actorVisualRotation(actor).Conjugate().Mul(gun_rot).Mul(bind_to_gun)
	bind := sk.Bones[wrist].Local.Rotation
	parent := maths.QIdentity()
	for i := sk.Bones[wrist].Parent; i >= 0; i = sk.Bones[i].Parent {
		bind = sk.Bones[i].Local.Rotation.Mul(bind)
		parent = local[i].Rotation.Mul(parent)
	}
	local[wrist].Rotation = parent.Conjugate().Mul(desired).Mul(bind).Normalize()
	local[hand].Rotation = sk.Bones[hand].Local.Rotation

}
