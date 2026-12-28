package arena

import "gokeen/engine/animations"
import maths "gokeen/engine/mathematics"
import "gokeen/game/session"
import "gokeen/levels"
import "testing"

func TestKeenReadingInterrupts(t *testing.T) {

	const dt = 1.0 / 60
	for _, delay := range []float32{.55, 8} {

		v := &Visual{}
		r := &v.reading
		tick := func() { r.advance(dt, false, 1.2, .6) }
		for i := 0; i < (keenReadDelay-1)*60; i++ {
			tick()
		}
		if r.state != "" || v.KeenGunWeight() != 1 {
			t.Fatal("Keen holstered early")
		}
		for i := 0; i < int((1+delay)*60); i++ {
			tick()
		}
		if delay < 1 && r.state != levels.StateSit || delay > 1 && r.state != levels.StateThink {
			t.Fatalf("unexpected state before interruption: %+v", r)
		}
		fold := r.fold
		// A single strafe tap against a wall is enough to wake Keen.
		v.NoteKeenInput(session.Command{Strafe: -1})
		tick()
		if r.state != levels.StateStand || r.fold >= fold || fold-r.fold > .03 {
			t.Fatalf("didn't reverse smoothly from %f: %+v", fold, r)
		}
		for i := 0; i < 40; i++ {
			tick()
		}
		if r.state != "" || v.KeenGunWeight() != 1 {
			t.Fatalf("Keen didn't return to ready: %+v", r)
		}

	}

}

func TestKeenReadingClipBoundaries(t *testing.T) {

	store := loadRigStore(t)
	sk, err := store.Skeleton("shared/skeleton/character/keen")
	if err != nil {
		t.Fatal(err)
	}
	clip := func(state string) animations.Clip {

		c, err := store.Clip(animations.ClipID("shared/clip/character/keen_" + state))
		if err != nil {
			t.Fatal(err)
		}
		if c.Duration <= 0 || c.Loop != (state == levels.StateThink) {
			t.Fatalf("incorrect duration or loop for %s", state)
		}
		return c

	}
	sit, read, stand := clip(levels.StateSit), clip(levels.StateThink), clip(levels.StateStand)
	seated := animations.Sample(&sk, &read, 0)
	for _, name := range []string{"BookL", "BookR"} {

		i := animations.BoneIndex(&sk, name)
		if i < 0 || seated[i].Scale.X < .99 || animations.Sample(&sk, &stand, stand.Duration)[i].Scale.X > .02 {
			t.Fatalf("%s not opened and stowed", name)
		}

	}
	want := animations.BuildPose(&sk, seated)
	for _, local := range [][]maths.Transform{animations.Sample(&sk, &sit, sit.Duration), animations.Sample(&sk, &stand, 0)} {

		got := animations.BuildPose(&sk, local)
		for i, m := range got.World {
			for j, x := range m {
				if d := x - want.World[i][j]; d < -.001 || d > .001 {
					t.Fatalf("%s jumps at reading boundary", sk.Bones[i].Name)
				}
			}
		}

	}

}
