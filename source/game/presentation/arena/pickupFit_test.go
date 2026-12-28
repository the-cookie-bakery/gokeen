package arena

import "gokeen/assets"
import "testing"

func TestPickupSpinFitsTile(t *testing.T) {

	store := loadRigStore(t)
	for _, name := range []string{
		"battery", "book", "burger", "cake", "chocolate", "gun", "key", "lollipop",
		"pizza", "pogostick", "soda", "teddy", "keycard_a", "keycard_b", "keycard_c",
		"keycard_d", "keycard_e", "keycard_f", "keycard_g", "keycard_h",
	} {

		mesh, err := store.Mesh(assets.MeshID("shared/mesh/item/" + name))
		if err != nil {
			t.Fatal(err)
		}
		fit := pickupFit(mesh)
		extent := float32(0)
		for _, v := range mesh.Vertices {

			p := fit.TransformPoint(v.Position)
			y := max(p.Y, -p.Y)
			p.Y = 0
			extent = max(extent, p.Length(), y)
			if p.Length() > .5 || y+.025 > .5 {
				t.Fatalf("%s clips the neighboring tile", name)
			}

		}
		if extent < .46 {
			t.Fatalf("%s too small: %v", name, extent)
		}

	}

}
