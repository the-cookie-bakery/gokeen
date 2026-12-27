package blenderasset

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"
)

type Severity string

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
)

type Diagnostic struct {
	Severity Severity `json:"severity"`
	Code     string   `json:"code"`
	Path     string   `json:"path,omitempty"`
	Message  string   `json:"message"`
}

func (d Diagnostic) String() string {
	where := ""
	if d.Path != "" {
		where = " [" + d.Path + "]"
	}
	return fmt.Sprintf("%s: %s%s: %s", d.Code, where, d.Severity, d.Message)
}

type Report struct {
	File        string       `json:"file"`
	Asset       string       `json:"asset,omitempty"`
	Diagnostics []Diagnostic `json:"diagnostics"`
}

func (r Report) HasErrors() bool {
	for _, d := range r.Diagnostics {
		if d.Severity == SeverityError {
			return true
		}
	}
	return false
}

func (r Report) Error() string {
	var b strings.Builder
	for _, d := range r.Diagnostics {
		if d.Severity == SeverityError {
			fmt.Fprintf(&b, "\n  %s", d.String())
		}
	}
	return b.String()
}

func ParseManifest(c *Capture) (*Manifest, []Diagnostic) {
	var diags []Diagnostic
	if !c.ManifestFound {
		diags = append(diags, Diagnostic{SeverityError, "MANIFEST001", "", "blend is missing Text datablock gokeen.asset.json"})
		return nil, diags
	}
	var m Manifest
	dec := json.NewDecoder(strings.NewReader(c.ManifestRaw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return nil, append(diags, Diagnostic{SeverityError, "MANIFEST002", "", "decode gokeen.asset.json: " + err.Error()})
	}
	if err := m.ValidateIdentity(); err != nil {
		diags = append(diags, Diagnostic{SeverityError, "MANIFEST003", "", err.Error()})
	}
	return &m, diags
}

var triangleLimits = map[string]int{
	"yorp":     30000,
	"garg":     50000,
	"vorticon": 60000,
}

var triangleMinimums = map[string]int{
	"yorp":     4000,
	"garg":     8000,
	"vorticon": 8000,
}

// Lint validates a capture against the asset-class contract. It performs no writes.
func Lint(c *Capture) Report {
	report := Report{Asset: c.Asset}
	add := func(sev Severity, code, path, format string, args ...any) {
		report.Diagnostics = append(report.Diagnostics, Diagnostic{sev, code, path, fmt.Sprintf(format, args...)})
	}
	m, manifestDiags := ParseManifest(c)
	report.Diagnostics = append(report.Diagnostics, manifestDiags...)
	if m == nil {
		return report
	}
	if m.Asset != c.Asset && c.Asset != "" {
		add(SeverityError, "MANIFEST004", "", "manifest asset %q does not match blend filename asset %q", m.Asset, c.Asset)
	}
	asset := m.Asset
	profile := m.LintProfile()
	a := c.Audit
	if len(a.LinkedLibraries) > 0 {
		add(SeverityError, "FILE001", "", "blend links external libraries: %s", strings.Join(a.LinkedLibraries, ", "))
	}
	if a.UnitSystem != "METRIC" || math.Abs(a.UnitScale-1) > 1e-4 {
		add(SeverityError, "UNIT001", "", "scene must use Metric units with scale 1.0 (got %s / %g)", a.UnitSystem, a.UnitScale)
	}
	if math.Abs(a.FPS-30) > 0.01 {
		add(SeverityError, "ANIM001", "", "scene frame rate must be 30 fps (got %g)", a.FPS)
	}
	if a.ActiveScene != asset {
		add(SeverityError, "SCENE001", "", "active scene is %q, want %q", a.ActiveScene, asset)
	}
	for _, want := range []string{asset, asset + "_export"} {
		found := false
		if want == asset {
			for _, n := range a.SceneNames {
				found = found || n == want
			}
		} else {
			found = a.ExportCollectionFound
		}
		if !found {
			add(SeverityError, "SCENE002", "", "missing required scene or collection %q", want)
		}
	}

	objectByName := make(map[string]AuditObject, len(a.ExportObjects))
	for _, obj := range a.ExportObjects {
		objectByName[obj.Name] = obj
		if strings.Contains(obj.Name, ".0") {
			add(SeverityError, "NAME001", obj.Name, "auto-suffixed Blender name is not allowed")
		}
		if obj.Constraints > 0 {
			add(SeverityError, "RIG010", obj.Name, "export object has %d live constraints", obj.Constraints)
		}
	}
	root, ok := objectByName[asset+"_root"]
	if !ok {
		add(SeverityError, "ROOT001", "", "missing required root empty %q in export collection", asset+"_root")
	} else {
		if root.Type != "EMPTY" || root.Parent != "" {
			add(SeverityError, "ROOT002", root.Name, "root must be an unparented EMPTY")
		}
		if !isZero(root.Location) || !isZero(root.Rotation) || !isOne(root.Scale) {
			add(SeverityError, "ROOT003", root.Name, "root transform must be applied at the origin (0,0,0 / 0 / 1)")
		}
	}
	armName := asset + "_rig"
	armAudit, hasArmAudit := objectByName[armName]
	if profile == "enemy" && !hasArmAudit {
		add(SeverityError, "RIG001", "", "missing required armature %q in export collection", armName)
	}
	if hasArmAudit || (profile == "enemy" && c.Armature == nil) {
		if !hasArmAudit {
			add(SeverityError, "RIG001", "", "missing required armature %q in export collection", armName)
		} else if armAudit.Type != "ARMATURE" || armAudit.Parent != asset+"_root" {
			add(SeverityError, "RIG002", armAudit.Name, "armature must be an ARMATURE parented to %s", asset+"_root")
		} else if !isZero(armAudit.Location) || !isZero(armAudit.Rotation) || !isOne(armAudit.Scale) {
			add(SeverityError, "RIG003", armAudit.Name, "armature transform must be applied")
		}
	}

	bones := map[string]CaptureBone{}
	var boneList []CaptureBone
	bonesOK := false
	if c.Armature == nil {
		if profile == "enemy" {
			add(SeverityError, "SKEL001", "", "no armature rest data was extracted")
		} else if m.SkeletonID != "" || len(m.Clips) > 0 {
			add(SeverityError, "SKEL001", "", "rig or clip metadata requires an armature")
		}
	} else {
		boneList = c.Armature.Bones
		bonesOK = len(boneList) > 0
		if !bonesOK {
			add(SeverityError, "SKEL002", "", "armature has no bones")
		}
		if len(boneList) > 64 {
			add(SeverityError, "SKEL003", "", "armature has %d bones, runtime limit is 64", len(boneList))
		}
		bonePattern := namePattern
		if profile != "enemy" {
			bonePattern = flexNamePattern
		}
		parentCount := map[string]int{}
		for i, b := range boneList {
			if !bonePattern.MatchString(b.Name) {
				add(SeverityError, "BONE001", b.Name, "bone name must use a supported identifier")
			}
			if _, dup := bones[b.Name]; dup {
				add(SeverityError, "BONE002", b.Name, "duplicate bone name")
			}
			bones[b.Name] = b
			if i == 0 {
				if b.Parent != "" {
					add(SeverityError, "SKEL004", b.Name, "first bone must be the root")
				}
			} else {
				if b.Parent == "" {
					add(SeverityError, "SKEL005", b.Name, "only the first bone may be a root")
				}
				parentCount[b.Parent]++
			}
		}
		if profile == "enemy" && m.Rig.Body == "" {
			add(SeverityError, "RIG021", "rig.body", "enemy assets must declare a body bone")
		}
		for _, role := range rigRoleNames(m.Rig) {
			if _, ok := bones[role]; !ok {
				add(SeverityError, "RIG020", role, "rig role references missing bone %q", role)
			}
		}
		if m.Rig.Body != "" && bones[m.Rig.Body].Name == "" {
			add(SeverityError, "RIG021", m.Rig.Body, "missing body bone")
		}
		for i, leg := range m.Rig.Legs {
			if leg.Side != -1 && leg.Side != 1 {
				add(SeverityError, "RIG022", fmt.Sprintf("rig.legs[%d]", i), "leg side must be -1 or 1")
			}
			if leg.Hip == "" || leg.Knee == "" || leg.End == "" {
				add(SeverityError, "RIG023", fmt.Sprintf("rig.legs[%d]", i), "leg requires hip, knee, and end bones")
			}
		}
		if profile == "enemy" && len(m.Rig.Eyes) == 0 {
			add(SeverityWarning, "RIG024", "rig.eyes", "no eye roles declared")
		}
	}

	// Mesh and geometry checks.
	usedMaterials := map[string]bool{}
	groupNames := map[string]bool{}
	totalVerts, totalTris := 0, 0
	meshCount := 0
	rigged := c.Armature != nil
	for _, mesh := range c.Meshes {
		path := mesh.Object
		meshCount++
		obj, ok := objectByName[mesh.Object]
		if !ok {
			add(SeverityError, "MESH001", path, "mesh object is not present in the export collection audit")
			continue
		}
		if !strings.HasPrefix(mesh.Object, asset+"_") || !namePattern.MatchString(mesh.Object) {
			add(SeverityError, "NAME002", path, "mesh object must be named %s_<part> in snake_case", asset)
		}
		if obj.Parent != asset+"_root" {
			add(SeverityError, "MESH002", path, "mesh must be parented to %s", asset+"_root")
		}
		if rigged {
			if len(obj.Modifiers) != 1 || obj.Modifiers[0] != "ARMATURE" {
				add(SeverityError, "MESH003", path, "mesh must have exactly one Armature modifier and no unapplied modifiers (got %v)", obj.Modifiers)
			}
		} else if len(obj.Modifiers) != 0 {
			add(SeverityError, "MESH003", path, "static mesh must have no modifiers (got %v)", obj.Modifiers)
		}
		if obj.HasShapeKeys {
			add(SeverityError, "MESH004", path, "shape keys are not supported")
		}
		if len(obj.MaterialSlots) == 0 {
			add(SeverityError, "MESH005", path, "mesh object has no material slots")
		}
		for _, slot := range obj.MaterialSlots {
			if slot == "" {
				add(SeverityError, "MESH005", path, "mesh object has an empty material slot")
			}
		}
		if mesh.Material == "" {
			add(SeverityError, "MESH006", path, "mesh has no material")
		} else {
			usedMaterials[mesh.Material] = true
		}
		if !contains(obj.UVLayers, "uv0") {
			add(SeverityError, "UV001", path, "mesh is missing required UV map 'uv0'")
		}
		for _, g := range obj.VertexGroups {
			groupNames[g] = true
			if bonesOK {
				if _, ok := bones[g]; !ok {
					add(SeverityError, "SKIN001", path, "vertex group %q does not match a bone", g)
				}
			}
		}
		if len(mesh.Indices)%3 != 0 {
			add(SeverityError, "GEOM001", path, "index count is not divisible by 3")
		}
		totalVerts += len(mesh.Vertices)
		totalTris += len(mesh.Indices) / 3
		for i, v := range mesh.Vertices {
			if !finite3(v.Position) || !finite3(v.Normal) {
				add(SeverityError, "GEOM002", fmt.Sprintf("%s.vertex[%d]", path, i), "non-finite position or normal")
				break
			}
			if profile == "enemy" && v.Position[1] < -0.03 {
				add(SeverityError, "GEOM003", fmt.Sprintf("%s.vertex[%d]", path, i), "geometry extends below the ground plane (Y=%g)", v.Position[1])
				break
			}
			nl := math.Sqrt(float64(v.Normal[0]*v.Normal[0] + v.Normal[1]*v.Normal[1] + v.Normal[2]*v.Normal[2]))
			if math.Abs(nl-1) > 0.02 {
				add(SeverityError, "GEOM004", fmt.Sprintf("%s.vertex[%d]", path, i), "normal is not unit length")
				break
			}
			if !finite2(v.UV0) {
				add(SeverityError, "UV002", fmt.Sprintf("%s.vertex[%d]", path, i), "uv0 is not finite")
				break
			}
			if profile == "enemy" && (v.UV0[0] < -0.001 || v.UV0[0] > 1.001 || v.UV0[1] < -0.001 || v.UV0[1] > 1.001) {
				add(SeverityError, "UV002", fmt.Sprintf("%s.vertex[%d]", path, i), "uv0 is outside the 0..1 atlas range")
				break
			}
			if rigged {
				if len(v.Groups) == 0 || len(v.Groups) > 4 {
					add(SeverityError, "SKIN002", fmt.Sprintf("%s.vertex[%d]", path, i), "vertex must have 1..4 bone weights (got %d)", len(v.Groups))
					break
				}
				var sum float32
				valid := true
				for _, g := range v.Groups {
					if g.Weight <= 0 || g.Weight > 1.0001 {
						valid = false
					}
					if bonesOK {
						if _, ok := bones[g.Name]; !ok {
							add(SeverityError, "SKIN003", fmt.Sprintf("%s.vertex[%d]", path, i), "vertex weight references non-bone group %q", g.Name)
							valid = false
						}
					}
					sum += g.Weight
				}
				if !valid {
					break
				}
				if math.Abs(float64(sum)-1) > 0.011 {
					add(SeverityError, "SKIN004", fmt.Sprintf("%s.vertex[%d]", path, i), "bone weights sum to %g, want 1.0", sum)
					break
				}
			}
		}
		for i, idx := range mesh.Indices {
			if int(idx) >= len(mesh.Vertices) {
				add(SeverityError, "GEOM005", fmt.Sprintf("%s.index[%d]", path, i), "index %d out of range", idx)
				break
			}
		}
	}
	if meshCount == 0 {
		add(SeverityError, "MESH007", "", "export collection contains no meshes")
	}
	if totalVerts == 0 || totalTris == 0 {
		add(SeverityError, "GEOM006", "", "asset contains no triangles")
	}
	if profile == "enemy" {
		if lo, ok := triangleMinimums[asset]; ok && totalTris < lo {
			add(SeverityError, "BUDGET001", "", "%s asset has %d triangles, minimum is %d", asset, totalTris, lo)
		}
		if hi, ok := triangleLimits[asset]; ok && totalTris > hi {
			add(SeverityError, "BUDGET002", "", "%s asset has %d triangles, limit is %d", asset, totalTris, hi)
		}
	} else if totalTris > 500000 {
		add(SeverityError, "BUDGET002", "", "%s asset has %d triangles, limit is %d", asset, totalTris, 500000)
	}
	if profile == "enemy" {
		// Ground contact and enemy metric scale sanity.
		minY, maxY := math.Inf(1), math.Inf(-1)
		maxAbsX := 0.0
		for _, mesh := range c.Meshes {
			for _, v := range mesh.Vertices {
				minY = math.Min(minY, float64(v.Position[1]))
				maxY = math.Max(maxY, float64(v.Position[1]))
				if ax := math.Abs(float64(v.Position[0])); ax > maxAbsX {
					maxAbsX = ax
				}
			}
		}
		if totalVerts > 0 {
			if math.Abs(minY) > 0.025 {
				add(SeverityError, "GROUND001", "", "lowest vertex is at Y=%g; feet must rest on Y=0", minY)
			}
			if h := maxY - minY; h < 0.4 || h > 3.0 {
				add(SeverityError, "SCALE001", "", "asset height %gm is outside the 0.4m..3.0m enemy range", h)
			}
			if maxAbsX > 2.0 {
				add(SeverityError, "SCALE002", "", "asset extends %gm from the center line; origin is not centered", maxAbsX)
			}
		}
	}

	// Materials and packed textures.
	materialNames := map[string]bool{}
	for _, n := range c.Audit.MaterialNames {
		materialNames[n] = true
	}
	if len(m.Materials) == 0 {
		add(SeverityError, "MAT001", "", "manifest declares no materials")
	}
	declaredImages := map[string]bool{}
	for matName, mm := range m.Materials {
		mmPath := "materials." + matName
		if !namePattern.MatchString(matName) || !strings.HasPrefix(matName, asset+"_") {
			add(SeverityError, "MAT002", mmPath, "material name must be %s_<surface> in snake_case", asset)
		}
		if !usedMaterials[matName] {
			add(SeverityError, "MAT003", mmPath, "declared material is not used by an exported mesh")
		}
		cm, ok := c.Materials[matName]
		if !ok || !materialNames[matName] {
			add(SeverityError, "MAT004", mmPath, "material %q does not exist in the blend", matName)
			continue
		}
		if !cm.HasPrincipled {
			add(SeverityError, "MAT005", mmPath, "material must use a Principled BSDF")
		}
		type imageSlot struct {
			name     string
			img      string
			required bool
			fixed    bool
		}
		slots := []imageSlot{
			{"albedo", mm.Albedo, true, true},
			{"surface", mm.Surface, profile == "enemy", true},
		}
		for i, layer := range mm.ExtraLayers {
			slots = append(slots, imageSlot{fmt.Sprintf("extra_layers[%d]", i), layer.Image, true, false})
		}
		if mm.Albedo == "" && len(mm.ExtraLayers) > 0 {
			// Extra layers alone are not a base; keep albedo required for consistency.
		}
		for _, slot := range slots {
			if slot.img == "" {
				if slot.required {
					add(SeverityError, "TEX001", mmPath, "missing required %s image", slot.name)
				}
				continue
			}
			if slot.fixed {
				wantName := matName + "_" + slot.name
				if slot.img != wantName {
					add(SeverityError, "TEX002", mmPath, "%s image must be named %q, got %q", slot.name, wantName, slot.img)
				}
			} else if !strings.HasPrefix(slot.img, matName+"_") {
				add(SeverityError, "TEX002", mmPath, "%s image %q must be prefixed with %q", slot.name, slot.img, matName+"_")
			}
			if declaredImages[slot.img] {
				add(SeverityError, "TEX003", mmPath, "image %q is referenced by more than one material", slot.img)
			}
			declaredImages[slot.img] = true
			if !contains(cm.Images, slot.img) {
				add(SeverityError, "TEX004", mmPath, "material %q has no Image Texture node using %q", matName, slot.img)
			}
			img, ok := c.Images[slot.img]
			if !ok {
				add(SeverityError, "TEX005", mmPath, "declared image %q does not exist", slot.img)
				continue
			}
			if !img.Packed || img.File == "" {
				add(SeverityError, "TEX006", mmPath, "image %q is not packed into the blend", slot.img)
			}
			if img.Width <= 0 || img.Height <= 0 || img.Width != img.Height || img.Width > 2048 || (img.Width&(img.Width-1)) != 0 {
				add(SeverityError, "TEX007", mmPath, "image %q must be a square power-of-two texture up to 2048 (got %dx%d)", slot.img, img.Width, img.Height)
			}
			if !strings.EqualFold(img.FileFormat, "PNG") && !strings.HasSuffix(strings.ToLower(img.File), ".png") {
				add(SeverityError, "TEX008", mmPath, "image %q must be PNG", slot.img)
			}
		}
		if mm.AlphaMode != "" && mm.AlphaMode != "opaque" && mm.AlphaMode != "mask" && mm.AlphaMode != "blend" {
			add(SeverityError, "MAT006", mmPath, "unknown alpha_mode %q", mm.AlphaMode)
		}
		if mm.AlbedoBlend != "" && parseBlend(mm.AlbedoBlend) == assetsBlendInvalid {
			add(SeverityError, "MAT007", mmPath, "unknown albedo_blend %q", mm.AlbedoBlend)
		}
		for i, layer := range mm.ExtraLayers {
			if layer.Blend != "" && parseBlend(layer.Blend) == assetsBlendInvalid {
				add(SeverityError, "MAT007", fmt.Sprintf("%s.extra_layers[%d]", mmPath, i), "unknown blend %q", layer.Blend)
			}
			if layer.UVSet > 1 {
				add(SeverityError, "MAT007", fmt.Sprintf("%s.extra_layers[%d]", mmPath, i), "unsupported uv_set %d", layer.UVSet)
			}
		}
	}
	for used := range usedMaterials {
		if _, ok := m.Materials[used]; !ok {
			add(SeverityError, "MAT007", used, "exported mesh uses undeclared material %q", used)
		}
	}

	// Clips and actions.
	declaredClips := map[string]bool{}
	declaredActions := map[string]bool{}
	for clip, cm := range m.Clips {
		if !namePattern.MatchString(clip) {
			add(SeverityError, "CLIP001", "clips."+clip, "clip name must be snake_case")
		}
		actionName := cm.Action
		if actionName == "" {
			actionName = asset + "_" + clip
		}
		declaredClips[actionName] = true
		declaredActions[actionName] = true
	}
	seenActions := map[string]bool{}
	sampleByAction := map[string]CaptureClip{}
	for _, clip := range c.Clips {
		sampleByAction[clip.Action] = clip
		seenActions[clip.Action] = true
	}
	for _, actionName := range c.Audit.AnimationClipNames {
		seenActions[actionName] = true
		if !declaredClips[actionName] {
			add(SeverityError, "CLIP002", actionName, "action is prefixed with %s_ but not declared in manifest clips", asset)
		}
		if _, ok := sampleByAction[actionName]; !ok && strings.HasPrefix(actionName, asset+"_") {
			add(SeverityError, "CLIP003", actionName, "action could not be sampled")
		}
	}
	for actionName := range declaredActions {
		if !seenActions[actionName] {
			add(SeverityError, "CLIP004", actionName, "declared clip has no matching Blender action %q", actionName)
		}
		clip, ok := sampleByAction[actionName]
		if !ok {
			continue
		}
		clipKey := strings.TrimPrefix(actionName, asset+"_")
		cm := m.Clips[clipKey]
		if cm.Loop && len(clip.Frames) < 2 {
			add(SeverityError, "CLIP005", actionName, "clip must contain at least two frames")
			continue
		}
		if len(clip.Frames) < 2 || clip.End <= clip.Start {
			add(SeverityError, "CLIP005", actionName, "clip must contain at least two frames")
			continue
		}
		if math.Abs(clip.FPS-30) > 0.01 {
			add(SeverityError, "CLIP006", actionName, "clip was sampled at %g fps, want 30", clip.FPS)
		}
		first, last := clip.Frames[0], clip.Frames[len(clip.Frames)-1]
		if len(first.Matrices) != len(last.Matrices) {
			add(SeverityError, "CLIP007", actionName, "inconsistent bone matrix count across frames")
		} else if cm.Loop {
			closed := true
			for bi := range first.Matrices {
				for k := 0; k < 16; k++ {
					if math.Abs(first.Matrices[bi][k]-last.Matrices[bi][k]) > 1e-3 {
						closed = false
						break
					}
				}
				if !closed {
					break
				}
			}
			if !closed {
				add(SeverityError, "CLIP008", actionName, "looping clip first frame does not match last frame")
			}
		}
		if profile == "enemy" && len(boneList) > 0 {
			rootIndex := 0
			maxHorizontal := 0.0
			for _, fr := range clip.Frames {
				if rootIndex >= len(fr.Matrices) {
					continue
				}
				mx := fr.Matrices[rootIndex]
				dx := math.Hypot(mx[3]-clip.Frames[0].Matrices[rootIndex][3], mx[7]-clip.Frames[0].Matrices[rootIndex][7])
				if dx > maxHorizontal {
					maxHorizontal = dx
				}
			}
			if maxHorizontal > 0.025 {
				add(SeverityError, "CLIP009", actionName, "root bone moves %gm horizontally; root motion must be in place", maxHorizontal)
			}
		}
	}

	if rigged {
		for _, obj := range a.ExportObjects {
			if obj.Type != "MESH" {
				continue
			}
			for _, g := range obj.VertexGroups {
				if !groupNames[g] {
					add(SeverityWarning, "SKIN005", obj.Name, "vertex group %q is not used by any exported vertex", g)
				}
			}
		}
	}
	sort.SliceStable(report.Diagnostics, func(i, j int) bool {
		if report.Diagnostics[i].Severity != report.Diagnostics[j].Severity {
			return report.Diagnostics[i].Severity == SeverityError
		}
		if report.Diagnostics[i].Code != report.Diagnostics[j].Code {
			return report.Diagnostics[i].Code < report.Diagnostics[j].Code
		}
		return report.Diagnostics[i].Path < report.Diagnostics[j].Path
	})
	return report
}

func rigRoleNames(r RigManifest) []string {
	var out []string
	add := func(s string) {
		if s != "" {
			out = append(out, s)
		}
	}
	add(r.Body)
	add(r.Jaw)
	add(r.Head)
	add(r.Weapon)
	for _, l := range r.Legs {
		add(l.Hip)
		add(l.Knee)
		add(l.End)
		add(l.Foot)
	}
	for _, e := range r.Eyes {
		add(e.Pivot)
		add(e.Gaze)
	}
	for _, a := range r.Arms {
		add(a.Upper)
		add(a.Lower)
		add(a.Hand)
	}
	return out
}

func isZero(v [3]float64) bool {
	return math.Abs(v[0]) < 1e-5 && math.Abs(v[1]) < 1e-5 && math.Abs(v[2]) < 1e-5
}

func isOne(v [3]float64) bool {
	return math.Abs(v[0]-1) < 1e-5 && math.Abs(v[1]-1) < 1e-5 && math.Abs(v[2]-1) < 1e-5
}

func finite2(v [2]float32) bool {
	return !math.IsNaN(float64(v[0])) && !math.IsInf(float64(v[0]), 0) && !math.IsNaN(float64(v[1])) && !math.IsInf(float64(v[1]), 0)
}

func finite3(v [3]float32) bool {
	return !math.IsNaN(float64(v[0])) && !math.IsInf(float64(v[0]), 0) &&
		!math.IsNaN(float64(v[1])) && !math.IsInf(float64(v[1]), 0) &&
		!math.IsNaN(float64(v[2])) && !math.IsInf(float64(v[2]), 0)
}

func contains(list []string, want string) bool {
	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false
}
