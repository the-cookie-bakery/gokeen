package importer

import (
	"testing"

	"gokeen/assets"
	maths "gokeen/engine/mathematics"
)

func TestSnapMeshToGridDropsDegenerateAndCompacts(t *testing.T) {
	pack := assets.NewPack()
	mesh := assets.Mesh{
		ID: "test_mesh",
		Vertices: []assets.Vertex{
			{Position: maths.V3(0.1, 0.1, 0.1)},
			{Position: maths.V3(2.1, 0.1, 0.1)},
			{Position: maths.V3(0.1, 0.1, 2.1)},
			// Collapses onto vertex 0 after snapping.
			{Position: maths.V3(0.2, 0.2, 0.2)},
		},
		Indices: []uint32{0, 1, 2, 0, 1, 3},
		Submeshes: []assets.Submesh{
			{Material: "mat_test", IndexStart: 0, IndexCount: 6},
		},
	}
	pack.Meshes[mesh.ID] = mesh
	pack.Materials["mat_test"] = assets.Material{
		ID: "mat_test", Name: "test", BaseColor: [4]float32{1, 1, 1, 1}, Shininess: 16,
	}
	if err := pack.Validate(); err != nil {
		t.Fatalf("test mesh invalid before snap: %v", err)
	}
	c := &Converter{pack: pack}
	removed, err := c.SnapMeshToGrid(mesh.ID, 1.0)
	if err != nil {
		t.Fatal(err)
	}
	if removed != 1 {
		t.Fatalf("removed = %d, want 1 degenerate triangle", removed)
	}
	got := pack.Meshes[mesh.ID]
	if len(got.Indices) != 3 || len(got.Submeshes) != 1 || got.Submeshes[0].IndexCount != 3 {
		t.Fatalf("snapped mesh indices/submeshes: i=%d subs=%+v", len(got.Indices), got.Submeshes)
	}
	if len(got.Vertices) != 3 {
		t.Fatalf("unused/collapsed vertices not compacted: %d", len(got.Vertices))
	}
	for i, v := range got.Vertices {
		if v.Position.X != float32(int(v.Position.X)) || v.Position.Y != float32(int(v.Position.Y)) || v.Position.Z != float32(int(v.Position.Z)) {
			t.Fatalf("vertex %d off grid: %v", i, v.Position)
		}
	}
}
