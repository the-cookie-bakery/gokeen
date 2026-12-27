package blenderasset

import (
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"gokeen/assets"
)

func validCapture(asset string) *Capture {
	manifest := Manifest{
		FormatVersion: 1,
		Asset:         asset,
		Style:         "shared",
		Category:      "enemy",
		Group:         asset,
		Rig: RigManifest{
			Body: "pelvis",
		},
		Clips: map[string]ClipManifest{"idle": {Loop: true}},
		Materials: map[string]MaterialManifest{
			asset + "_skin": {
				Albedo: asset + "_skin_albedo", Surface: asset + "_skin_surface",
				BaseColor: [4]float32{1, 1, 1, 1}, Shininess: 32,
			},
		},
	}
	raw, _ := json.Marshal(manifest)
	identity := []float64{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}
	meshName := asset + "_body"
	clipName := asset + "_idle"
	matName := asset + "_skin"
	return &Capture{
		BlenderVersion: "5.3.1",
		Asset:          asset,
		ManifestRaw:    string(raw),
		ManifestFound:  true,
		Audit: Audit{
			SceneNames: []string{asset}, ActiveScene: asset, UnitSystem: "METRIC", UnitScale: 1, FPS: 30,
			CollectionNames:  []string{asset + "_export", asset + "_source"},
			ExportCollection: asset + "_export", ExportCollectionFound: true,
			ExportObjects: []AuditObject{
				{Name: asset + "_root", Type: "EMPTY", Scale: [3]float64{1, 1, 1}, Collections: []string{asset + "_export"}},
				{Name: asset + "_rig", Type: "ARMATURE", Parent: asset + "_root", Scale: [3]float64{1, 1, 1}, Collections: []string{asset + "_export"}},
				{Name: meshName, Type: "MESH", Parent: asset + "_root", Scale: [3]float64{1, 1, 1},
					Modifiers: []string{"ARMATURE"}, MaterialSlots: []string{matName}, VertexGroups: []string{"pelvis"},
					UVLayers: []string{"uv0"}, Collections: []string{asset + "_export"}},
			},
			ActionNames: []string{clipName}, AnimationClipNames: []string{clipName},
			MaterialNames: []string{matName}, ImageNames: []string{asset + "_skin_albedo", asset + "_skin_surface"},
			TextNames: []string{ManifestTextName},
		},
		Meshes: []CaptureMesh{{
			Object: meshName, Material: matName,
			Vertices: []CaptureVertex{
				{Position: [3]float32{0, 0, 0}, Normal: [3]float32{0, 1, 0}, Groups: []CaptureWeight{{Name: "pelvis", Weight: 1}}},
				{Position: [3]float32{0.3, 0.2, 0}, Normal: [3]float32{0, 1, 0}, Groups: []CaptureWeight{{Name: "pelvis", Weight: 1}}},
				{Position: [3]float32{0, 0.5, 0}, Normal: [3]float32{0, 1, 0}, Groups: []CaptureWeight{{Name: "pelvis", Weight: 1}}},
			},
			Indices: []uint32{0, 1, 2},
		}},
		Armature: &CaptureArmature{Object: asset + "_rig", Bones: []CaptureBone{
			{Name: "root", Deform: true, Matrix: identity},
			{Name: "pelvis", Parent: "root", Deform: true, Matrix: identity},
		}},
		Clips: []CaptureClip{{
			Action: clipName, FPS: 30, Start: 0, End: 1,
			Frames: []CaptureFrame{
				{Frame: 0, Matrices: [][]float64{identity, identity}},
				{Frame: 1, Matrices: [][]float64{identity, identity}},
			},
		}},
		Materials: map[string]CaptureMaterial{
			matName: {Images: []string{asset + "_skin_albedo", asset + "_skin_surface"}, HasPrincipled: true},
		},
		Images: map[string]CaptureImage{
			asset + "_skin_albedo":  {Packed: true, Width: 256, Height: 256, File: "textures/a.png", FileFormat: "PNG", Colorspace: "sRGB"},
			asset + "_skin_surface": {Packed: true, Width: 256, Height: 256, File: "textures/s.png", FileFormat: "PNG", Colorspace: "Non-Color"},
		},
	}
}

func hasCode(report Report, code string) bool {
	for _, d := range report.Diagnostics {
		if d.Code == code && d.Severity == SeverityError {
			return true
		}
	}
	return false
}

func TestLintAcceptsValidCapture(t *testing.T) {
	report := Lint(validCapture("testcreature"))
	if report.HasErrors() {
		t.Fatalf("valid capture failed lint:%s", report.Error())
	}
}

func TestLintRejectsContractViolations(t *testing.T) {
	cases := []struct {
		name string
		code string
		mut  func(*Capture)
	}{
		{"missing manifest", "MANIFEST001", func(c *Capture) { c.ManifestFound = false }},
		{"unpacked texture", "TEX006", func(c *Capture) {
			img := c.Images["testcreature_skin_albedo"]
			img.Packed = false
			img.File = ""
			c.Images["testcreature_skin_albedo"] = img
		}},
		{"undeclared action", "CLIP002", func(c *Capture) {
			c.Audit.ActionNames = append(c.Audit.ActionNames, "testcreature_extra")
			c.Audit.AnimationClipNames = append(c.Audit.AnimationClipNames, "testcreature_extra")
		}},
		{"bad bone name", "BONE001", func(c *Capture) {
			c.Armature.Bones[1].Name = "Pelvis"
		}},
		{"bad mesh name", "NAME002", func(c *Capture) {
			c.Audit.ExportObjects[2].Name = "Body"
			c.Meshes[0].Object = "Body"
		}},
		{"loop mismatch", "CLIP008", func(c *Capture) {
			bad := []float64{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0.1, 0, 1}
			c.Clips[0].Frames[1].Matrices[1] = bad
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := validCapture("testcreature")
			tc.mut(c)
			report := Lint(c)
			if !hasCode(report, tc.code) {
				t.Fatalf("expected %s, got:%s", tc.code, report.Error())
			}
		})
	}
}

func TestCompileProducesRuntimePack(t *testing.T) {
	c := validCapture("testcreature")
	work := t.TempDir()
	for name, img := range c.Images {
		path := filepath.Join(work, filepath.FromSlash(img.File))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		pic := image.NewRGBA(image.Rect(0, 0, 4, 4))
		for y := 0; y < 4; y++ {
			for x := 0; x < 4; x++ {
				pic.SetRGBA(x, y, color.RGBA{uint8(x * 60), uint8(y * 60), 128, 255})
			}
		}
		if err := png.Encode(f, pic); err != nil {
			t.Fatal(err)
		}
		f.Close()
		img.Width, img.Height = 4, 4
		c.Images[name] = img
	}
	pack, err := Compile(c, work)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := pack.Meshes["shared/mesh/enemy/testcreature"]; !ok {
		t.Fatal("missing compiled mesh")
	}
	if _, ok := pack.Skeletons["shared/skeleton/enemy/testcreature"]; !ok {
		t.Fatal("missing compiled skeleton")
	}
	if _, ok := pack.Clips["shared/clip/enemy/testcreature_idle"]; !ok {
		t.Fatal("missing compiled clip")
	}
	mat, ok := pack.Materials["shared/material/enemy/testcreature_skin"]
	if !ok || len(mat.Layers) != 2 || mat.Layers[1].Flags&assets.MaterialLayerFlagSurface == 0 {
		t.Fatalf("unexpected material: %+v", mat)
	}
	if len(pack.Meshes["shared/mesh/enemy/testcreature"].Submeshes) != 1 {
		t.Fatal("expected one submesh")
	}
}

func TestParseManifestRejectsUnknownFormat(t *testing.T) {
	c := validCapture("testcreature")
	c.ManifestRaw = strings.Replace(c.ManifestRaw, `"format_version":1`, `"format_version":99`, 1)
	_, diags := ParseManifest(c)
	if len(diags) == 0 {
		t.Fatal("expected manifest format error")
	}
}
