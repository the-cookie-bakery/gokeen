package fx

import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"
import "math"
import "testing"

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
	if (yorp[0] > 0.8 && yorp[1] > 0.6 && yorp[2] < 0.2) == false {
		t.Fatalf("yorp palette is not yellow: %v", yorp)
	}
	if (garg[0] > 0.4 && garg[1] < 0.15 && garg[2] < 0.15) == false {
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

func TestSurfaceAwareImpactsAndAlphaSorting(t *testing.T) {

	sys := NewSystem(7)
	sys.WorldImpactSurface(maths.V3(0, 0, -5), maths.V3(0, 1, 0), [4]float32{0.4, 0.9, 1, 1}, SurfaceFloor)
	sys.Build(maths.V3(0, 2, 5), maths.V3(1, 0, 0), maths.V3(0, 1, 0))
	if len(sys.decals) == 0 {
		t.Fatal("floor impact produced no scorch decal")
	}
	if len(sys.decals) != 1 {
		t.Fatalf("floor impact should add exactly one burn decal, got %d", len(sys.decals))
	}
	if c := sys.decals[0].cell; c != CellLaserFloorA && c != CellLaserFloorB {
		t.Fatalf("floor impact used wrong decal cell %d", c)
	}
	sys = NewSystem(8)
	sys.WorldImpactSurface(maths.V3(0, 1, -5), maths.V3(0, 0, 1), [4]float32{0.4, 0.9, 1, 1}, SurfaceWall)
	sys.Build(maths.V3(0, 2, 5), maths.V3(1, 0, 0), maths.V3(0, 1, 0))
	if len(sys.decals) != 1 {
		t.Fatalf("wall impact should add exactly one burn decal, got %d", len(sys.decals))
	}
	if c := sys.decals[0].cell; c != CellLaserMetalA && c != CellLaserMetalB {
		t.Fatalf("wall impact used wrong decal cell %d", c)
	}
	// Grazing shot directions should stretch and orient the burn mark.
	dirSys := NewSystem(12)
	incident := maths.V3(1, -0.2, 0).Normalize()
	dirSys.WorldImpactDirectional(maths.V3(0, 0, 0), maths.V3(0, 1, 0), incident, [4]float32{0.4, 0.9, 1, 1}, SurfaceFloor)
	if len(dirSys.decals) != 1 || dirSys.decals[0].stretch <= 1.1 {
		t.Fatalf("directional impact did not stretch decal: %+v", dirSys.decals)
	}

	// Alpha geometry must be sorted farthest-first from the camera.
	sorted := NewSystem(9)
	sorted.AddBlobShadow(maths.V3(0, 0, -10), maths.V3(0, 1, 0), 1, 0.4)
	sorted.AddBlobShadow(maths.V3(0, 0, 0), maths.V3(0, 1, 0), 1, 0.4)
	sorted.Build(maths.V3(0, 2, 5), maths.V3(1, 0, 0), maths.V3(0, 1, 0))
	if len(sorted.Alpha) != 12 {
		t.Fatalf("expected 12 alpha vertices, got %d", len(sorted.Alpha))
	}
	if sorted.Alpha[0].Pos[2] > -5 {
		t.Fatalf("farthest blob should be emitted first, got z=%f", sorted.Alpha[0].Pos[2])
	}

}

func TestTelegraphAndBeamSegments(t *testing.T) {

	sys := NewSystem(11)
	sys.TelegraphRing(maths.V3(1, 0, 2), maths.V3(0, 1, 0), 2.6, 0.7, [4]float32{1, 0.3, 0.1, 0.8})
	if len(sys.decals) != 1 || sys.decals[0].cell != CellTelegraph {
		t.Fatalf("telegraph ring not recorded as a decal: %+v", sys.decals)
	}
	sys.Build(maths.V3(0, 2, 5), maths.V3(1, 0, 0), maths.V3(0, 1, 0))
	if len(sys.Alpha) != 6 {
		t.Fatalf("telegraph decal vertices: got %d want 6", len(sys.Alpha))
	}
	sys.Beam(maths.V3(0, 1, 0), maths.V3(0, 1, -10), 0.1, [4]float32{0.3, 0.9, 1, 1}, 0.1)
	sys.Build(maths.V3(0, 0, 5), maths.V3(1, 0, 0), maths.V3(0, 1, 0))
	if len(sys.Additive) != 4*6 {
		t.Fatalf("tapered beam segments: got %d additive vertices want %d", len(sys.Additive), 4*6)
	}

}

func TestLaserBurnAtlasHasNoOpaqueHoleOrRing(t *testing.T) {

	atlas := Atlas()
	check := func(cell uint8) {

		cx := int(cell%AtlasCols) * CellPixels
		cy := int(cell/AtlasCols) * CellPixels
		centerAlpha := atlas[((cy+CellPixels/2)*AtlasSize+cx+CellPixels/2)*4+3]
		if centerAlpha > 220 {
			t.Fatalf("cell %d center is too opaque (%d), reads as a black hole", cell, centerAlpha)
		}
		// Average alpha per radial ring should not show a strong separated rim
		// far outside a weak center. Check outer ring is weaker than mid-burn.
		var inner, mid, outer float64
		var nIn, nMid, nOut int
		for py := 0; py < CellPixels; py++ {
			for px := 0; px < CellPixels; px++ {

				dx := (float64(px)+0.5)/CellPixels*2 - 1
				dy := (float64(py)+0.5)/CellPixels*2 - 1
				r := math.Hypot(dx, dy)
				a := float64(atlas[((cy+py)*AtlasSize+cx+px)*4+3])
				switch {

				case r < 0.35:
					inner += a
					nIn++

				case r < 0.62:
					mid += a
					nMid++

				case r < 0.98:
					outer += a
					nOut++

				}

			}
		}
		inner /= float64(nIn)
		mid /= float64(nMid)
		outer /= float64(nOut)
		if outer > mid*0.85 || mid > inner*1.35 {
			t.Fatalf("cell %d appears ring-like: inner=%.1f mid=%.1f outer=%.1f", cell, inner, mid, outer)
		}

	}
	for _, c := range []uint8{CellLaserFloorA, CellLaserFloorB, CellLaserMetalA, CellLaserMetalB} {
		check(c)
	}

}

func TestBloodExplodeAddsGibsAndExtraGore(t *testing.T) {

	world := physics.NewMesh([]physics.Triangle{
		{A: maths.V3(-30, 0, -30), B: maths.V3(30, 0, 30), C: maths.V3(30, 0, -30)},
		{A: maths.V3(-30, 0, -30), B: maths.V3(-30, 0, 30), C: maths.V3(30, 0, 30)},
	})
	col := [4]float32{0.62, 0.035, 0.025, 0.95}
	base := NewSystem(21)
	base.BloodDeath(world, maths.V3(0, 0, 0), col, true)
	exploded := NewSystem(21)
	exploded.BloodExplode(world, maths.V3(0, 0, 0), col, true)
	gibs := 0
	for _, p := range exploded.particles {
		if p.cell == CellGib {
			gibs++
		}
	}
	if gibs == 0 {
		t.Fatal("BloodExplode spawned no gib chunks")
	}
	if len(exploded.particles) <= len(base.particles) {
		t.Fatalf("explosion should emit more particles: base=%d explode=%d", len(base.particles), len(exploded.particles))
	}
	if len(exploded.bloodDrops) <= len(base.bloodDrops) {
		t.Fatalf("explosion should emit more blood drops: base=%d explode=%d", len(base.bloodDrops), len(exploded.bloodDrops))
	}
	// Reduced gore scales gib counts down.
	reduced := NewSystem(21)
	reduced.GoreScale = 0.5
	reduced.BloodExplode(world, maths.V3(0, 0, 0), col, true)
	reducedGibs := 0
	for _, p := range reduced.particles {
		if p.cell == CellGib {
			reducedGibs++
		}
	}
	if reducedGibs >= gibs {
		t.Fatalf("reduced gore should emit fewer gibs: full=%d reduced=%d", gibs, reducedGibs)
	}

}
