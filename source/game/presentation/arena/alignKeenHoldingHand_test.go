package arena

import "gokeen/engine/animations"
import maths "gokeen/engine/mathematics"
import "gokeen/game/session"
import "math"
import "testing"

func TestKeenWalkingGrip(t *testing.T) {

	rig, sk, ok := buildLocomotionRig(loadRigStore(t), "shared/mesh/character/keen_skinned", keenRigSpec(PlayerModelScale))
	if ok == false {
		t.Fatal("missing Keen rig")
	}
	left := animations.BoneIndex(&sk, "HandL")
	right := animations.BoneIndex(&sk, "HandR")
	if left < 0 || right < 0 {
		t.Fatal("missing hand bones")
	}
	actor := session.Actor{Kind: session.KindKeen}
	for frame := 0; frame < 120; frame++ {

		actor.Yaw = float32(frame) * 0.02
		actor.Pitch = 0.4 * float32(math.Sin(float64(frame)*0.07))
		aim := session.AimDirection(actor.Yaw, actor.Pitch)
		rig.Update(1.0/60, animations.LocomotionInput{
			Speed: 2.4, ForwardSpeed: 2.4, Holding: true, AimPitch: actor.Pitch,
		})
		local := rig.Evaluate(nil)
		before := animations.BuildPose(&sk, local)
		alignKeenHoldingHand(local, &sk, &actor, aim, 0)
		after := animations.BuildPose(&sk, local)
		if after.Skin[left] != before.Skin[left] {
			t.Fatalf("gun alignment disturbed the swinging left hand at frame %d", frame)
		}
		world := actorVisualRotation(&actor)
		forward := world.Rotate(after.Skin[right].TransformVector(maths.V3(0, -1, 0)))
		up := world.Rotate(after.Skin[right].TransformVector(maths.V3(0, 0, 1)))
		sight := QuatFromForward(aim).Rotate(maths.V3(0, 1, 0))
		if forward.Sub(aim).Length() > 0.001 || up.Sub(sight).Length() > 0.001 {
			t.Fatalf("right hand slipped off the pistol at frame %d", frame)
		}

	}

}
