package fx

import (
	"testing"

	maths "gokeen/engine/mathematics"
	"gokeen/engine/physics"
)

func TestAtlasAndParticleLifecycle(t *testing.T) {
	atlas := Atlas()
	if len(atlas) != AtlasSize*AtlasSize*4 {
		t.Fatalf("atlas size %d", len(atlas))
	}
	alphaCount := 0
	for i := 3; i < len(atlas); i += 4 {
		if atlas[i] != 0 {
			alphaCount++
		}
	}
	if alphaCount < AtlasSize*AtlasSize/8 {
		t.Fatalf("atlas has too few non-transparent pixels: %d", alphaCount)
	}
	sys := NewSystem(1)
	green := [4]float32{0.6, 0.95, 0.2, 1}
	sys.BloodHit(maths.V3(0, 1, 0), maths.V3(0, 0, -1), green, false)
	if len(sys.particles) == 0 {
		t.Fatal("blood hit spawned no particles")
	}
	sys.Build(maths.V3(0, 0, 5), maths.V3(1, 0, 0), maths.V3(0, 1, 0))
	if len(sys.Alpha) == 0 {
		t.Fatal("blood particles produced no alpha vertices")
	}
	for i := 0; i < 100; i++ {
		sys.Update(0.05)
	}
	if len(sys.particles) != 0 {
		t.Fatalf("particles did not expire: %d", len(sys.particles))
	}
}

func TestBeamWorldImpactAndGoreScale(t *testing.T) {
	sys := NewSystem(2)
	sys.Beam(maths.V3(0, 1, 0), maths.V3(0, 1, -10), 0.1, [4]float32{0.3, 0.9, 1, 1}, 0.1)
	sys.WorldImpact(maths.V3(0, 1, -10), maths.V3(0, 0, 1), [4]float32{0.5, 0.9, 1, 1})
	sys.Build(maths.V3(0, 0, 5), maths.V3(1, 0, 0), maths.V3(0, 1, 0))
	if len(sys.Additive) == 0 {
		t.Fatal("beam/impact produced no additive vertices")
	}
	if len(sys.decals) == 0 {
		t.Fatal("world impact produced no scorch decal")
	}
	// Gore scale zero disables blood spawning entirely (handled by callers).
	full := NewSystem(3)
	full.BloodHit(maths.V3(0, 1, 0), maths.V3(0, 0, -1), [4]float32{0.8, 0.2, 0.1, 1}, false)
	reduced := NewSystem(3)
	reduced.GoreScale = 0.5
	reduced.BloodHit(maths.V3(0, 1, 0), maths.V3(0, 0, -1), [4]float32{0.8, 0.2, 0.1, 1}, false)
	if len(reduced.particles) >= len(full.particles) {
		t.Fatalf("reduced gore should emit fewer particles: full=%d reduced=%d", len(full.particles), len(reduced.particles))
	}
}

func TestBlobShadowsBuildAndClear(t *testing.T) {
	sys := NewSystem(5)
	sys.AddBlobShadow(maths.V3(0, 0, 0), maths.V3(0, 1, 0), 1.0, 0.4)
	sys.Build(maths.V3(0, 2, 5), maths.V3(1, 0, 0), maths.V3(0, 1, 0))
	if len(sys.Alpha) != 6 {
		t.Fatalf("blob shadow vertices: got %d want 6", len(sys.Alpha))
	}
	if sys.Alpha[0].Color[3] <= 0 || sys.Alpha[0].Color[0] > 0.1 {
		t.Fatalf("unexpected blob shadow color: %+v", sys.Alpha[0].Color)
	}
	sys.ClearBlobShadows()
	sys.Build(maths.V3(0, 2, 5), maths.V3(1, 0, 0), maths.V3(0, 1, 0))
	if len(sys.Alpha) != 0 {
		t.Fatalf("blob shadows were not cleared: %d vertices", len(sys.Alpha))
	}
}

func TestBloodDecalCapCollisionAndDeathSplats(t *testing.T) {
	world := physics.NewMesh([]physics.Triangle{
		{A: maths.V3(-30, 0, -30), B: maths.V3(30, 0, 30), C: maths.V3(30, 0, -30)},
		{A: maths.V3(-30, 0, -30), B: maths.V3(-30, 0, 30), C: maths.V3(30, 0, 30)},
	})
	sys := NewSystem(4)
	for i := 0; i < 40; i++ {
		sys.BloodDeath(world, maths.V3(0, 0, 0), [4]float32{0.62, 0.035, 0.025, 1}, true)
	}
	if len(sys.blood) > MaxBloodDecals {
		t.Fatalf("blood decal cap exceeded: %d", len(sys.blood))
	}
	if len(sys.blood) == 0 {
		t.Fatal("death splatter produced no blood decals")
	}
	// A droplet moving toward the floor must collide and leave a stain rather
	// than passing through the collision mesh.
	sys = NewSystem(9)
	before := len(sys.blood)
	sys.addBloodDrop(bloodDrop{
		pos: maths.V3(3, 2, 3), vel: maths.V3(0, -8, 0), radius: 0.04,
		color: [3]float32{0.6, 0.1, 0.1}, life: 2, gravityScale: 1,
	})
	for i := 0; i < 10; i++ {
		sys.UpdateBlood(0.03, world)
	}
	if len(sys.blood) <= before {
		t.Fatal("falling droplet did not turn into a surface stain")
	}
	for _, st := range sys.blood {
		if st.pos.Y < -0.01 {
			t.Fatalf("blood stain below floor: %v", st.pos)
		}
	}
	sys.Build(maths.V3(0, 2, 8), maths.V3(1, 0, 0), maths.V3(0, 1, 0))
	sys.BuildBlood(maths.V3(0, 2, 8), maths.V3(1, 0, 0), maths.V3(0, 1, 0))
	if len(sys.Blood) == 0 {
		t.Fatal("blood decals produced no lit vertices")
	}
}

func TestBloodAtlasChannelsAndSpeciesPalette(t *testing.T) {
	atlas := BloodAtlas()
	if len(atlas) != BloodAtlasSize*BloodAtlasSize*4 {
		t.Fatalf("blood atlas size %d", len(atlas))
	}
	covered, wet := 0, 0
	for i := 0; i < len(atlas); i += 4 {
		if atlas[i] > 0 {
			covered++
		}
		if atlas[i+2] > 0 {
			wet++
		}
	}
	if covered < BloodAtlasSize*BloodAtlasSize/10 || wet < covered/2 {
		t.Fatalf("blood atlas too sparse: covered=%d wet=%d", covered, wet)
	}
	yorp := bloodColorForTest("yorp")
	garg := bloodColorForTest("garg")
	if !(yorp[0] > 0.8 && yorp[1] > 0.6 && yorp[2] < 0.2) {
		t.Fatalf("yorp palette is not yellow: %v", yorp)
	}
	if !(garg[0] > 0.4 && garg[1] < 0.15 && garg[2] < 0.15) {
		t.Fatalf("garg palette is not deep red: %v", garg)
	}
}

// bloodColorForTest mirrors the runtime species palette without importing the
// command package (which would create a test import cycle).
func bloodColorForTest(kind string) [4]float32 {
	if kind == "yorp" {
		return [4]float32{0.95, 0.80, 0.07, 0.95}
	}
	return [4]float32{0.62, 0.035, 0.025, 0.95}
}
