package arena

import "gokeen/engine/animations"
import "math"
import "testing"

func TestKeenHurtStartsInAimAndGuardsFace(t *testing.T) {

	store := loadRigStore(t)
	sk, err := store.Skeleton("shared/skeleton/character/keen")
	if err != nil {
		t.Fatal(err)
	}
	load := func(state string) animations.Clip {

		c, err := store.Clip(animations.ClipID("shared/clip/character/keen_" + state))
		if err != nil {
			t.Fatal(err)
		}
		return c

	}
	aim, hurt := load("aim"), load("hurt")
	aimPose := animations.BuildPose(&sk, animations.Sample(&sk, &aim, 0))
	for _, seconds := range []float32{0, hurt.Duration} {

		got := animations.BuildPose(&sk, animations.Sample(&sk, &hurt, seconds))
		for i, m := range got.World {
			for j, x := range m {
				if d := x - aimPose.World[i][j]; d < -.002 || d > .002 {
					t.Fatalf("hurt at %v leaves aim pose on %s", seconds, sk.Bones[i].Name)
				}
			}
		}

	}
	guard := animations.BuildPose(&sk, animations.Sample(&sk, &hurt, hurt.Duration/2))
	pos := func(name string) [3]float32 {

		m := guard.World[animations.BoneIndex(&sk, name)]
		return [3]float32{m[12], m[13], m[14]}

	}
	shoulder, elbow, wrist, head := pos("ShoulderR"), pos("ElbowR"), pos("WristR"), pos("Head")
	dx, dy, dz := wrist[0]-elbow[0], wrist[1]-elbow[1], wrist[2]-elbow[2]
	elevation := math.Atan2(float64(dy), math.Hypot(float64(dx), float64(dz))) * 180 / math.Pi
	if elevation < 78 || elevation > 86 {
		t.Fatalf("forearm guard angle %.1f degrees, want about 80", elevation)
	}
	if wrist[1] < shoulder[1]+.10 || wrist[1] < elbow[1]+.20 {
		t.Fatalf("guard arm not raised: shoulder=%v elbow=%v wrist=%v", shoulder, elbow, wrist)
	}
	if math.Abs(float64(wrist[0]-head[0])) > .12 || wrist[2] <= head[2] {
		t.Fatalf("guard hand not in front of face: head=%v wrist=%v", head, wrist)
	}

}
