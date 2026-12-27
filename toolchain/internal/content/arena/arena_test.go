package arena

import "gokeen/assets"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"
import "math"
import "testing"

func TestArenaPackIsDeterministicAndComplete(t *testing.T) {

	p1 := assets.NewPack()
	p2 := assets.NewPack()
	if err := AddToPack(p1); err != nil {
		t.Fatal(err)
	}
	if err := AddToPack(p2); err != nil {
		t.Fatal(err)
	}
	if err := p1.Validate(); err != nil {
		t.Fatal(err)
	}
	assetsList := VisualAssets()
	if len(assetsList) < 12 {
		t.Fatalf("expected split arena assets, got %d", len(assetsList))
	}
	seen := make(map[assets.MeshID]bool)
	for _, def := range assetsList {

		if seen[def.MeshID] == true {
			t.Fatalf("duplicate arena mesh id %q", def.MeshID)
		}
		seen[def.MeshID] = true
		m1, ok := p1.Meshes[def.MeshID]
		if ok == false {
			t.Fatalf("visual asset %q missing", def.Name)
		}
		m2 := p2.Meshes[def.MeshID]
		if len(m1.Vertices) != len(m2.Vertices) || len(m1.Indices) != len(m2.Indices) {
			t.Fatalf("arena asset %q size changed between builds", def.Name)
		}
		for i := range m1.Vertices {
			if m1.Vertices[i] != m2.Vertices[i] {
				t.Fatalf("asset %q vertex %d is not deterministic", def.Name, i)
			}
		}
		if len(m1.Submeshes) != 1 {
			t.Fatalf("asset %q expected one submesh, got %d", def.Name, len(m1.Submeshes))
		}

	}
	if _, ok := p1.Meshes[CollisionMesh]; ok == false {
		t.Fatal("collision mesh missing")
	}
	if _, ok := p1.Meshes["arena/mesh/level/visual"]; ok == true {
		t.Fatal("combined arena visual mesh should be removed")
	}
	lvl := BuildLevel()
	if lvl.Rules == nil || lvl.Rules.PogoAllowed {
		t.Fatalf("arena must explicitly disable pogo: %+v", lvl.Rules)
	}
	if err := lvl.Validate(storeResolver{p1}, nil); err != nil {
		t.Fatalf("arena level invalid: %v", err)
	}
	if len(lvl.Geometry) != len(assetsList)+1 {
		t.Fatalf("arena geometry entries = %d, want %d", len(lvl.Geometry), len(assetsList)+1)
	}
	visible := 0
	for _, g := range lvl.Geometry {

		if g.Visible == nil {
			t.Fatalf("arena geometry %q must set visible explicitly", g.ID)
		}
		if *g.Visible {
			visible++
		}

	}
	if visible != len(assetsList) {
		t.Fatalf("visible arena geometry = %d, want %d", visible, len(assetsList))
	}

}

type storeResolver struct{ p *assets.Pack }

func (r storeResolver) HasStyle(id string) bool { return id == "arena" }

func (r storeResolver) HasMesh(id string) bool { _, ok := r.p.Meshes[assets.MeshID(id)]; return ok }
func (r storeResolver) HasMaterial(id string) bool {

	_, ok := r.p.Materials[assets.MaterialID(id)]
	return ok

}
func (r storeResolver) HasTexture(id string) bool {

	_, ok := r.p.Textures[assets.TextureID(id)]
	return ok

}
func (r storeResolver) HasSkeleton(id string) bool { return false }
func (r storeResolver) HasClip(id string) bool     { return false }

func TestArenaSpawnMarkersRestOnWalkableFloor(t *testing.T) {

	p := assets.NewPack()
	if err := AddToPack(p); err != nil {
		t.Fatal(err)
	}
	mesh := p.Meshes[CollisionMesh]
	positions := make([]maths.Vec3, len(mesh.Vertices))
	for i, v := range mesh.Vertices {
		positions[i] = v.Position
	}
	world := physics.NewMesh(physics.TrianglesFromIndexed(positions, mesh.Indices))
	lvl := BuildLevel()
	checked := 0
	entities := append([]struct {
		id  string
		pos maths.Vec3
	}{}, struct {
		id  string
		pos maths.Vec3
	}{id: "spawn", pos: lvl.Spawn.Position.Vector()})
	for _, e := range lvl.Entities {
		if e.Type == "keen_spawn" || e.Type == "yorp_spawn" || e.Type == "garg_spawn" {
			entities = append(entities, struct {
				id  string
				pos maths.Vec3
			}{id: e.ID, pos: e.Transform.Position.Vector()})
		}
	}
	for _, e := range entities {

		checked++
		origin := e.pos.Add(maths.V3(0, 0.5, 0))
		hit, ok := world.Raycast(maths.NewRay(origin, maths.V3(0, -1, 0)), 2.0)
		if ok == false || hit.Normal.Y < 0.7 {
			t.Fatalf("%s: no floor below %v (hit=%v ok=%v)", e.id, e.pos, hit, ok)
		}
		if math.Abs(float64(hit.Point.Y-e.pos.Y)) > 0.05 {
			t.Fatalf("%s: spawn height %v does not match floor %v", e.id, e.pos.Y, hit.Point.Y)
		}

	}
	if checked < 10 {
		t.Fatalf("expected many spawn markers, checked %d", checked)
	}

}

func TestArenaLanesAreOpen(t *testing.T) {

	p := assets.NewPack()
	if err := AddToPack(p); err != nil {
		t.Fatal(err)
	}
	mesh := p.Meshes[CollisionMesh]
	positions := make([]maths.Vec3, len(mesh.Vertices))
	for i, v := range mesh.Vertices {
		positions[i] = v.Position
	}
	world := physics.NewMesh(physics.TrianglesFromIndexed(positions, mesh.Indices))

	// Push a player-sized capsule from the middle floor up each left ramp.
	// Horizontal movement plus a slight downward bias is how the controller
	// climbs: the capsule solver projects it up the sloped surface.
	for _, z := range []float32{-7.5, 7.5} {

		pos := maths.V3(-14.0, 0.05, z)
		for i := 0; i < 600; i++ {

			capsule := physics.NewCapsule(pos.Add(maths.V3(0, 0.55, 0)), pos.Add(maths.V3(0, 3.2-0.55, 0)), 0.55)
			moved, _ := world.MoveCapsule(capsule, maths.V3(-0.03, -0.015, 0))
			pos = moved.A.Sub(maths.V3(0, 0.55, 0))

		}
		if pos.X > -23.5 {
			t.Fatalf("ramp at z=%v blocked: x=%v", z, pos.X)
		}
		if pos.Y < 3.7 {
			t.Fatalf("ramp at z=%v did not climb to the terrace: y=%v (x=%v)", z, pos.Y, pos.X)
		}

	}

}
