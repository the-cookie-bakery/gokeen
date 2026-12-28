package blenderasset

import "encoding/json"
import "gokeen/assets"
import "image"
import "image/color"
import "image/png"
import "os"
import "path/filepath"
import "strings"
import "testing"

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
		Clips: map[string]ClipManifest{
			"idle": {Loop: true}, "walk": {Loop: true}, "run": {Loop: true},
			"attack": {Loop: false}, "hurt": {Loop: false}, "die": {Loop: false},
		},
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
	clipNames := []string{"idle", "walk", "run", "attack", "hurt", "die"}
	actions := make([]string, len(clipNames))
	captureClips := make([]CaptureClip, len(clipNames))
	for i, state := range clipNames {

		actions[i] = asset + "_" + state
		captureClips[i] = CaptureClip{
			Action: actions[i], FPS: 30, Start: 0, End: 1,
			Frames: []CaptureFrame{
				{Frame: 0, Matrices: [][]float64{identity, identity}},
				{Frame: 1, Matrices: [][]float64{identity, identity}},
			},
		}

	}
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
			ActionNames: append([]string(nil), actions...), AnimationClipNames: append([]string(nil), actions...),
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
		Clips: captureClips,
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
	if report.HasErrors() == true {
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
		{"missing common state", "CLIP010", func(c *Capture) {

			c.ManifestRaw = strings.Replace(c.ManifestRaw, `"attack":`, `"unused":`, 1)

		}},
		{"retired clip alias", "CLIP011", func(c *Capture) {

			c.ManifestRaw = strings.Replace(c.ManifestRaw, `"attack":`, `"shoot":`, 1)

		}},
		{"retired think2 alias", "CLIP011", func(c *Capture) {

			c.ManifestRaw = strings.Replace(c.ManifestRaw, `"hurt":`, `"think2":`, 1)

		}},
		{"retired scan alias", "CLIP011", func(c *Capture) {

			c.ManifestRaw = strings.Replace(c.ManifestRaw, `"run":`, `"scan":`, 1)

		}},
		{"retired lunge alias", "CLIP011", func(c *Capture) {

			c.ManifestRaw = strings.Replace(c.ManifestRaw, `"die":`, `"lunge":`, 1)

		}},
		{"retired spit alias", "CLIP011", func(c *Capture) {

			c.ManifestRaw = strings.Replace(c.ManifestRaw, `"walk":`, `"spit":`, 1)

		}},
		{"unpaired jump and land", "CLIP012", func(c *Capture) {

			c.ManifestRaw = strings.Replace(c.ManifestRaw, `"die":`, `"jump":{}, "die":`, 1)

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
			if hasCode(report, tc.code) == false {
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
	if _, ok := pack.Meshes["shared/mesh/enemy/testcreature"]; ok == false {
		t.Fatal("missing compiled mesh")
	}
	if _, ok := pack.Skeletons["shared/skeleton/enemy/testcreature"]; ok == false {
		t.Fatal("missing compiled skeleton")
	}
	if _, ok := pack.Clips["shared/clip/enemy/testcreature_idle"]; ok == false {
		t.Fatal("missing compiled clip")
	}
	mat, ok := pack.Materials["shared/material/enemy/testcreature_skin"]
	if ok == false || len(mat.Layers) != 2 || mat.Layers[1].Flags&assets.MaterialLayerFlagSurface == 0 {
		t.Fatalf("unexpected material: %+v", mat)
	}
	if len(pack.Meshes["shared/mesh/enemy/testcreature"].Submeshes) != 1 {
		t.Fatal("expected one submesh")
	}

}

func TestCompileSupportsSharedAnimationAlias(t *testing.T) {

	c := validCapture("testcreature")
	// Both walk and run reference the same sampled action, like the robot.
	c.ManifestRaw = strings.Replace(c.ManifestRaw, `"walk":{"loop":true}`, `"walk":{"loop":true,"action":"testcreature_run"}`, 1)
	c.Audit.ActionNames = []string{"testcreature_idle", "testcreature_run", "testcreature_attack", "testcreature_hurt", "testcreature_die"}
	c.Audit.AnimationClipNames = append([]string(nil), c.Audit.ActionNames...)
	kept := c.Clips[:0]
	for _, clip := range c.Clips {
		if clip.Action != "testcreature_walk" {
			kept = append(kept, clip)
		}
	}
	c.Clips = kept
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
	walk, walk_ok := pack.Clips["shared/clip/enemy/testcreature_walk"]
	run, run_ok := pack.Clips["shared/clip/enemy/testcreature_run"]
	if walk_ok == false || run_ok == false || len(walk.Tracks) != len(run.Tracks) || walk.Duration != run.Duration {
		t.Fatalf("shared action alias not compiled: walk=%v run=%v", walk_ok, run_ok)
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

func validStaticCapture(asset, style, category string) *Capture {

	manifest := Manifest{
		FormatVersion: 1,
		Asset:         asset,
		Style:         style,
		Category:      category,
		Group:         asset,
		Profile:       "",
		MeshID:        style + "/mesh/" + category + "/" + asset,
		MeshName:      asset + " mesh",
		Metadata:      map[string]string{"source": "unit test"},
		Materials: map[string]MaterialManifest{
			asset + "_surface": {
				ID:        style + "/material/" + category + "/" + asset + "_surface",
				Name:      "Surface",
				Albedo:    asset + "_surface_albedo",
				BaseColor: [4]float32{1, 1, 1, 1}, Shininess: 16,
			},
		},
	}
	raw, _ := json.Marshal(manifest)
	meshName := asset + "_part"
	matName := asset + "_surface"
	return &Capture{
		BlenderVersion: "5.3.1",
		Asset:          asset,
		ManifestRaw:    string(raw),
		ManifestFound:  true,
		Audit: Audit{
			SceneNames: []string{asset}, ActiveScene: asset, UnitSystem: "METRIC", UnitScale: 1, FPS: 30,
			CollectionNames:  []string{asset + "_export"},
			ExportCollection: asset + "_export", ExportCollectionFound: true,
			ExportObjects: []AuditObject{
				{Name: asset + "_root", Type: "EMPTY", Scale: [3]float64{1, 1, 1}, Collections: []string{asset + "_export"}},
				{Name: meshName, Type: "MESH", Parent: asset + "_root", Scale: [3]float64{1, 1, 1},
					MaterialSlots: []string{matName}, UVLayers: []string{"uv0"}, Collections: []string{asset + "_export"}},
			},
			MaterialNames: []string{matName}, ImageNames: []string{asset + "_surface_albedo"},
			TextNames: []string{ManifestTextName},
		},
		Meshes: []CaptureMesh{{
			Object: meshName, Material: matName,
			Vertices: []CaptureVertex{
				{Position: [3]float32{0, 0, 0}, Normal: [3]float32{0, 1, 0}},
				{Position: [3]float32{1, 0, 0}, Normal: [3]float32{0, 1, 0}, UV0: [2]float32{1, 0}},
				{Position: [3]float32{0, 0, 1}, Normal: [3]float32{0, 1, 0}, UV0: [2]float32{0, 1}},
			},
			Indices: []uint32{0, 1, 2},
		}},
		Materials: map[string]CaptureMaterial{
			matName: {Images: []string{asset + "_surface_albedo"}, HasPrincipled: true},
		},
		Images: map[string]CaptureImage{
			asset + "_surface_albedo": {Packed: true, Width: 64, Height: 64, File: "textures/a.png", FileFormat: "PNG", Colorspace: "sRGB"},
		},
	}

}

func materializeStaticImages(t *testing.T, c *Capture) string {

	t.Helper()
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
		pic.Set(0, 0, color.RGBA{255, 255, 255, 255})
		if err := png.Encode(f, pic); err != nil {
			t.Fatal(err)
		}
		f.Close()
		img.Width, img.Height = 4, 4
		c.Images[name] = img

	}
	return work

}

func TestStaticAssetProfilesLintAndCompile(t *testing.T) {
	for _, tc := range []struct{ asset, style, category string }{
		{"crate", "arena", "block"},
		{"gun", "shared", "item"},
		{"exit_sign", "shared", "prop"},
		{"hero", "shared", "character"},
	} {

		c := validStaticCapture(tc.asset, tc.style, tc.category)
		if report := Lint(c); report.HasErrors() == true {
			t.Fatalf("%s static asset failed lint:%s", tc.asset, report.Error())
		}
		work := materializeStaticImages(t, c)
		pack, err := Compile(c, work)
		if err != nil {
			t.Fatal(err)
		}
		meshID := assets.MeshID(tc.style + "/mesh/" + tc.category + "/" + tc.asset)
		mesh, ok := pack.Meshes[meshID]
		if ok == false || mesh.Skeleton != "" {
			t.Fatalf("%s compiled mesh mismatch: %+v", tc.asset, mesh)
		}
		matID := assets.MaterialID(tc.style + "/material/" + tc.category + "/" + tc.asset + "_surface")
		if _, ok := pack.Materials[matID]; ok == false {
			t.Fatalf("%s missing compiled material %s", tc.asset, matID)
		}

	}
}

func TestStaticMutationAndProfileValidation(t *testing.T) {

	c := validStaticCapture("crate", "arena", "block")
	c.Audit.ExportObjects[1].Modifiers = []string{"ARMATURE"}
	if report := Lint(c); hasCode(report, "MESH003") == false {
		t.Fatalf("expected static modifier rejection, got:%s", report.Error())
	}
	c = validStaticCapture("crate", "arena", "block")
	var raw map[string]any
	_ = json.Unmarshal([]byte(c.ManifestRaw), &raw)
	raw["profile"] = "invalid_profile"
	encoded, _ := json.Marshal(raw)
	c.ManifestRaw = string(encoded)
	if report := Lint(c); hasCode(report, "MANIFEST003") == false {
		t.Fatalf("expected invalid profile rejection, got:%s", report.Error())
	}

}

func TestCompileDeterministicBytes(t *testing.T) {

	c1 := validStaticCapture("crate", "arena", "block")
	c2 := validStaticCapture("crate", "arena", "block")
	w1 := materializeStaticImages(t, c1)
	w2 := materializeStaticImages(t, c2)
	p1, err := Compile(c1, w1)
	if err != nil {
		t.Fatal(err)
	}
	p2, err := Compile(c2, w2)
	if err != nil {
		t.Fatal(err)
	}
	d1, err := assets.WritePack(p1)
	if err != nil {
		t.Fatal(err)
	}
	d2, err := assets.WritePack(p2)
	if err != nil {
		t.Fatal(err)
	}
	if string(d1) != string(d2) {
		t.Fatal("compiled pack bytes are not deterministic")
	}

}
