package arena

import "gokeen/engine/animations"
import maths "gokeen/engine/mathematics"
import "math"
import "testing"

func TestKeenJumpTracksAndPlantsBothFeet(t *testing.T) {

	store := loadRigStore(t)
	spec := keenRigSpec(PlayerModelScale)
	rig, sk, ok := buildLocomotionRig(store, "shared/mesh/character/keen_skinned", spec)
	if ok == false {
		t.Fatal("missing Keen rig")
	}
	jump, err := store.Clip("shared/clip/character/keen_jump")
	if err != nil {
		t.Fatal(err)
	}
	land, err := store.Clip("shared/clip/character/keen_land")
	if err != nil {
		t.Fatal(err)
	}
	const dt = 1.0 / 120
	for i := 0; i < 60; i++ {
		rig.Update(dt, animations.LocomotionInput{Speed: 6})
	}
	// Run through takeoff, apex, descent and the first two landing frames.
	for i := 0; i < 96; i++ {

		air := i < 88
		phase := float32(i) / 88
		rig.Update(dt, animations.LocomotionInput{
			Speed: 6, Holding: true, Airborne: air, AuthoredAirPose: true,
			VerticalVelocity: spec.JumpSpeed * (1 - 2*phase),
		})
		clip, seconds := &jump, phase*jump.Duration
		if air == false {
			clip, seconds = &land, float32(i-87)*dt
		}
		pose := animations.BuildPose(&sk, rig.Evaluate(animations.Sample(&sk, clip, seconds)))
		point := func(name string) maths.Vec3 {
			return pose.World[animations.BoneIndex(&sk, name)].TransformPoint(maths.Vec3{})
		}
		for _, name := range []string{"AnkleL", "AnkleR"} {

			index := animations.BoneIndex(&sk, name)
			// Skin transforms are relative to bind, where the soles touch Y=0.
			sole := pose.Skin[index].TransformPoint(maths.Vec3{})
			if math.Abs(float64(sole.X)) > .015 {
				t.Fatalf("%s drifted sideways at tick %d: %+v", name, i, sole)
			}
			if (i == 44 && sole.Y < .08) || (air == false && math.Abs(float64(sole.Y)) > .003) {
				t.Fatalf("%s wrong height at tick %d: %+v", name, i, sole)
			}

		}
		if i == 44 && point("WristL").Z <= point("ShoulderL").Z {
			t.Fatal("free arm swung behind Keen at the apex")
		}

	}

}
