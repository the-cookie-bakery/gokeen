package blenderasset

import "fmt"
import "math"
import "sort"
import "strings"

// Lint validates a capture against the asset-class contract. It performs no writes.
func Lint(c *Capture) Report {

	report := Report{Asset: c.Asset}
	add := func(sev Severity, code, path, format string, args ...any) {
		report.Diagnostics = append(report.Diagnostics, Diagnostic{sev, code, path, fmt.Sprintf(format, args...)})
	}
	m, manifest_diags := ParseManifest(c)
	report.Diagnostics = append(report.Diagnostics, manifest_diags...)
	if m != nil {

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
			if found == false {
				add(SeverityError, "SCENE002", "", "missing required scene or collection %q", want)
			}

		}

		object_by_name := make(map[string]AuditObject, len(a.ExportObjects))
		for _, obj := range a.ExportObjects {

			object_by_name[obj.Name] = obj
			if strings.Contains(obj.Name, ".0") == true {
				add(SeverityError, "NAME001", obj.Name, "auto-suffixed Blender name is not allowed")
			}
			if obj.Constraints > 0 {
				add(SeverityError, "RIG010", obj.Name, "export object has %d live constraints", obj.Constraints)
			}

		}
		root, ok := object_by_name[asset+"_root"]
		if ok == false {
			add(SeverityError, "ROOT001", "", "missing required root empty %q in export collection", asset+"_root")
		} else {

			if root.Type != "EMPTY" || root.Parent != "" {
				add(SeverityError, "ROOT002", root.Name, "root must be an unparented EMPTY")
			}
			if isZero(root.Location) == false || isZero(root.Rotation) == false || isOne(root.Scale) == false {
				add(SeverityError, "ROOT003", root.Name, "root transform must be applied at the origin (0,0,0 / 0 / 1)")
			}

		}
		arm_name := asset + "_rig"
		arm_audit, has_arm_audit := object_by_name[arm_name]
		if profile == "enemy" && has_arm_audit == false {
			add(SeverityError, "RIG001", "", "missing required armature %q in export collection", arm_name)
		}
		if has_arm_audit || (profile == "enemy" && c.Armature == nil) {
			if has_arm_audit == false {
				add(SeverityError, "RIG001", "", "missing required armature %q in export collection", arm_name)
			} else if arm_audit.Type != "ARMATURE" || arm_audit.Parent != asset+"_root" {
				add(SeverityError, "RIG002", arm_audit.Name, "armature must be an ARMATURE parented to %s", asset+"_root")
			} else if isZero(arm_audit.Location) == false || isZero(arm_audit.Rotation) == false || isOne(arm_audit.Scale) == false {
				add(SeverityError, "RIG003", arm_audit.Name, "armature transform must be applied")
			}
		}

		bones := map[string]CaptureBone{}
		var bone_list []CaptureBone
		bones_ok := false
		if c.Armature == nil {
			if profile == "enemy" {
				add(SeverityError, "SKEL001", "", "no armature rest data was extracted")
			} else if m.SkeletonID != "" || len(m.Clips) > 0 {
				add(SeverityError, "SKEL001", "", "rig or clip metadata requires an armature")
			}
		} else {

			bone_list = c.Armature.Bones
			bones_ok = len(bone_list) > 0
			if bones_ok == false {
				add(SeverityError, "SKEL002", "", "armature has no bones")
			}
			if len(bone_list) > 64 {
				add(SeverityError, "SKEL003", "", "armature has %d bones, runtime limit is 64", len(bone_list))
			}
			bone_pattern := namePattern
			if profile != "enemy" {
				bone_pattern = flexNamePattern
			}
			parent_count := map[string]int{}
			for i, b := range bone_list {

				if bone_pattern.MatchString(b.Name) == false {
					add(SeverityError, "BONE001", b.Name, "bone name must use a supported identifier")
				}
				if _, dup := bones[b.Name]; dup == true {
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
					parent_count[b.Parent]++

				}

			}
			if profile == "enemy" && m.Rig.Body == "" {
				add(SeverityError, "RIG021", "rig.body", "enemy assets must declare a body bone")
			}
			for _, role := range rigRoleNames(m.Rig) {
				if _, ok := bones[role]; ok == false {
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
		used_materials := map[string]bool{}
		group_names := map[string]bool{}
		total_verts, total_tris := 0, 0
		mesh_count := 0
		rigged := c.Armature != nil
		for _, mesh := range c.Meshes {

			path := mesh.Object
			mesh_count++
			obj, ok := object_by_name[mesh.Object]
			if ok == false {

				add(SeverityError, "MESH001", path, "mesh object is not present in the export collection audit")
				continue

			}
			if strings.HasPrefix(mesh.Object, asset+"_") == false || namePattern.MatchString(mesh.Object) == false {
				add(SeverityError, "NAME002", path, "mesh object must be named %s_<part> in snake_case", asset)
			}
			if obj.Parent != asset+"_root" {
				add(SeverityError, "MESH002", path, "mesh must be parented to %s", asset+"_root")
			}
			if rigged == true {
				if len(obj.Modifiers) != 1 || obj.Modifiers[0] != "ARMATURE" {
					add(SeverityError, "MESH003", path, "mesh must have exactly one Armature modifier and no unapplied modifiers (got %v)", obj.Modifiers)
				}
			} else if len(obj.Modifiers) != 0 {
				add(SeverityError, "MESH003", path, "static mesh must have no modifiers (got %v)", obj.Modifiers)
			}
			if obj.HasShapeKeys == true {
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
				used_materials[mesh.Material] = true
			}
			if contains(obj.UVLayers, "uv0") == false {
				add(SeverityError, "UV001", path, "mesh is missing required UV map 'uv0'")
			}
			for _, g := range obj.VertexGroups {

				group_names[g] = true
				if bones_ok == true {
					if _, ok := bones[g]; ok == false {
						add(SeverityError, "SKIN001", path, "vertex group %q does not match a bone", g)
					}
				}

			}
			if len(mesh.Indices)%3 != 0 {
				add(SeverityError, "GEOM001", path, "index count is not divisible by 3")
			}
			total_verts += len(mesh.Vertices)
			total_tris += len(mesh.Indices) / 3
			for i, v := range mesh.Vertices {

				if finite3(v.Position) == false || finite3(v.Normal) == false {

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
				if finite2(v.UV0) == false {

					add(SeverityError, "UV002", fmt.Sprintf("%s.vertex[%d]", path, i), "uv0 is not finite")
					break

				}
				if profile == "enemy" && (v.UV0[0] < -0.001 || v.UV0[0] > 1.001 || v.UV0[1] < -0.001 || v.UV0[1] > 1.001) {

					add(SeverityError, "UV002", fmt.Sprintf("%s.vertex[%d]", path, i), "uv0 is outside the 0..1 atlas range")
					break

				}
				if rigged == true {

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
						if bones_ok == true {
							if _, ok := bones[g.Name]; ok == false {

								add(SeverityError, "SKIN003", fmt.Sprintf("%s.vertex[%d]", path, i), "vertex weight references non-bone group %q", g.Name)
								valid = false

							}
						}
						sum += g.Weight

					}
					if valid == false {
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
		if mesh_count == 0 {
			add(SeverityError, "MESH007", "", "export collection contains no meshes")
		}
		if total_verts == 0 || total_tris == 0 {
			add(SeverityError, "GEOM006", "", "asset contains no triangles")
		}
		if profile == "enemy" {

			if lo, ok := triangleMinimums[asset]; ok && total_tris < lo {
				add(SeverityError, "BUDGET001", "", "%s asset has %d triangles, minimum is %d", asset, total_tris, lo)
			}
			if hi, ok := triangleLimits[asset]; ok && total_tris > hi {
				add(SeverityError, "BUDGET002", "", "%s asset has %d triangles, limit is %d", asset, total_tris, hi)
			}

		} else if total_tris > 500000 {
			add(SeverityError, "BUDGET002", "", "%s asset has %d triangles, limit is %d", asset, total_tris, 500000)
		}
		if profile == "enemy" {
			// Ground contact and enemy metric scale sanity.
			min_y, max_y := math.Inf(1), math.Inf(-1)
			max_abs_x := 0.0
			for _, mesh := range c.Meshes {
				for _, v := range mesh.Vertices {

					min_y = math.Min(min_y, float64(v.Position[1]))
					max_y = math.Max(max_y, float64(v.Position[1]))
					if ax := math.Abs(float64(v.Position[0])); ax > max_abs_x {
						max_abs_x = ax
					}

				}
			}
			if total_verts > 0 {

				if math.Abs(min_y) > 0.025 {
					add(SeverityError, "GROUND001", "", "lowest vertex is at Y=%g; feet must rest on Y=0", min_y)
				}
				if h := max_y - min_y; h < 0.4 || h > 3.0 {
					add(SeverityError, "SCALE001", "", "asset height %gm is outside the 0.4m..3.0m enemy range", h)
				}
				if max_abs_x > 2.0 {
					add(SeverityError, "SCALE002", "", "asset extends %gm from the center line; origin is not centered", max_abs_x)
				}

			}

		}

		// Materials and packed textures.
		material_names := map[string]bool{}
		for _, n := range c.Audit.MaterialNames {
			material_names[n] = true
		}
		if len(m.Materials) == 0 {
			add(SeverityError, "MAT001", "", "manifest declares no materials")
		}
		declared_images := map[string]bool{}
		for mat_name, mm := range m.Materials {

			mm_path := "materials." + mat_name
			if namePattern.MatchString(mat_name) == false || strings.HasPrefix(mat_name, asset+"_") == false {
				add(SeverityError, "MAT002", mm_path, "material name must be %s_<surface> in snake_case", asset)
			}
			if used_materials[mat_name] == false {
				add(SeverityError, "MAT003", mm_path, "declared material is not used by an exported mesh")
			}
			cm, ok := c.Materials[mat_name]
			if ok == false || material_names[mat_name] == false {

				add(SeverityError, "MAT004", mm_path, "material %q does not exist in the blend", mat_name)
				continue

			}
			if cm.HasPrincipled == false {
				add(SeverityError, "MAT005", mm_path, "material must use a Principled BSDF")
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

					if slot.required == true {
						add(SeverityError, "TEX001", mm_path, "missing required %s image", slot.name)
					}
					continue

				}
				if slot.fixed == true {

					want_name := mat_name + "_" + slot.name
					if slot.img != want_name {
						add(SeverityError, "TEX002", mm_path, "%s image must be named %q, got %q", slot.name, want_name, slot.img)
					}

				} else if strings.HasPrefix(slot.img, mat_name+"_") == false {
					add(SeverityError, "TEX002", mm_path, "%s image %q must be prefixed with %q", slot.name, slot.img, mat_name+"_")
				}
				if declared_images[slot.img] == true {
					add(SeverityError, "TEX003", mm_path, "image %q is referenced by more than one material", slot.img)
				}
				declared_images[slot.img] = true
				if contains(cm.Images, slot.img) == false {
					add(SeverityError, "TEX004", mm_path, "material %q has no Image Texture node using %q", mat_name, slot.img)
				}
				img, ok := c.Images[slot.img]
				if ok == false {

					add(SeverityError, "TEX005", mm_path, "declared image %q does not exist", slot.img)
					continue

				}
				if img.Packed == false || img.File == "" {
					add(SeverityError, "TEX006", mm_path, "image %q is not packed into the blend", slot.img)
				}
				if img.Width <= 0 || img.Height <= 0 || img.Width != img.Height || img.Width > 2048 || (img.Width&(img.Width-1)) != 0 {
					add(SeverityError, "TEX007", mm_path, "image %q must be a square power-of-two texture up to 2048 (got %dx%d)", slot.img, img.Width, img.Height)
				}
				if strings.EqualFold(img.FileFormat, "PNG") == false && strings.HasSuffix(strings.ToLower(img.File), ".png") == false {
					add(SeverityError, "TEX008", mm_path, "image %q must be PNG", slot.img)
				}

			}
			if mm.AlphaMode != "" && mm.AlphaMode != "opaque" && mm.AlphaMode != "mask" && mm.AlphaMode != "blend" {
				add(SeverityError, "MAT006", mm_path, "unknown alpha_mode %q", mm.AlphaMode)
			}
			if mm.AlbedoBlend != "" && parseBlend(mm.AlbedoBlend) == assetsBlendInvalid {
				add(SeverityError, "MAT007", mm_path, "unknown albedo_blend %q", mm.AlbedoBlend)
			}
			for i, layer := range mm.ExtraLayers {

				if layer.Blend != "" && parseBlend(layer.Blend) == assetsBlendInvalid {
					add(SeverityError, "MAT007", fmt.Sprintf("%s.extra_layers[%d]", mm_path, i), "unknown blend %q", layer.Blend)
				}
				if layer.UVSet > 1 {
					add(SeverityError, "MAT007", fmt.Sprintf("%s.extra_layers[%d]", mm_path, i), "unsupported uv_set %d", layer.UVSet)
				}

			}

		}
		for used := range used_materials {
			if _, ok := m.Materials[used]; ok == false {
				add(SeverityError, "MAT007", used, "exported mesh uses undeclared material %q", used)
			}
		}

		// Clips and actions.
		declared_clips := map[string]bool{}
		declared_actions := map[string]bool{}
		for clip, cm := range m.Clips {

			if namePattern.MatchString(clip) == false {
				add(SeverityError, "CLIP001", "clips."+clip, "clip name must be snake_case")
			}
			if replacement, retired := RetiredClipAliases[clip]; retired == true {
				add(SeverityError, "CLIP011", "clips."+clip, "clip name %q is retired; use common state %q", clip, replacement)
			}
			action_name := cm.Action
			if action_name == "" {
				action_name = asset + "_" + clip
			}
			declared_clips[action_name] = true
			declared_actions[action_name] = true

		}
		if RequiresCommonClips(profile) && (c.Armature != nil || len(m.Clips) > 0) {

			for _, state := range RequiredCommonClips {

				if _, ok := m.Clips[state]; ok == false {
					add(SeverityError, "CLIP010", "clips", "missing required common state %q (required: %s)", state, strings.Join(RequiredCommonClips, ", "))
				}

			}

		}
		_, has_jump := m.Clips["jump"]
		_, has_land := m.Clips["land"]
		if has_jump != has_land {
			add(SeverityError, "CLIP012", "clips", "jump and land must be authored as a pair")
		}
		seen_actions := map[string]bool{}
		sample_by_action := map[string]CaptureClip{}
		for _, clip := range c.Clips {

			sample_by_action[clip.Action] = clip
			seen_actions[clip.Action] = true

		}
		for _, action_name := range c.Audit.AnimationClipNames {

			seen_actions[action_name] = true
			if declared_clips[action_name] == false {
				add(SeverityError, "CLIP002", action_name, "action is prefixed with %s_ but not declared in manifest clips", asset)
			}
			if _, ok := sample_by_action[action_name]; ok == false && strings.HasPrefix(action_name, asset+"_") {
				add(SeverityError, "CLIP003", action_name, "action could not be sampled")
			}

		}
		for action_name := range declared_actions {

			if seen_actions[action_name] == false {
				add(SeverityError, "CLIP004", action_name, "declared clip has no matching Blender action %q", action_name)
			}
			clip, ok := sample_by_action[action_name]
			if ok == false {
				continue
			}
			clip_key := strings.TrimPrefix(action_name, asset+"_")
			cm := m.Clips[clip_key]
			if cm.Loop && len(clip.Frames) < 2 {

				add(SeverityError, "CLIP005", action_name, "clip must contain at least two frames")
				continue

			}
			if len(clip.Frames) < 2 || clip.End <= clip.Start {

				add(SeverityError, "CLIP005", action_name, "clip must contain at least two frames")
				continue

			}
			if math.Abs(clip.FPS-30) > 0.01 {
				add(SeverityError, "CLIP006", action_name, "clip was sampled at %g fps, want 30", clip.FPS)
			}
			first, last := clip.Frames[0], clip.Frames[len(clip.Frames)-1]
			if len(first.Matrices) != len(last.Matrices) {
				add(SeverityError, "CLIP007", action_name, "inconsistent bone matrix count across frames")
			} else if cm.Loop == true {

				closed := true
				for bi := range first.Matrices {

					for k := 0; k < 16; k++ {
						if math.Abs(first.Matrices[bi][k]-last.Matrices[bi][k]) > 1e-3 {

							closed = false
							break

						}
					}
					if closed == false {
						break
					}

				}
				if closed == false {
					add(SeverityError, "CLIP008", action_name, "looping clip first frame does not match last frame")
				}

			}
			if profile == "enemy" && len(bone_list) > 0 {

				root_index := 0
				max_horizontal := 0.0
				for _, fr := range clip.Frames {

					if root_index >= len(fr.Matrices) {
						continue
					}
					mx := fr.Matrices[root_index]
					dx := math.Hypot(mx[3]-clip.Frames[0].Matrices[root_index][3], mx[7]-clip.Frames[0].Matrices[root_index][7])
					if dx > max_horizontal {
						max_horizontal = dx
					}

				}
				if max_horizontal > 0.025 {
					add(SeverityError, "CLIP009", action_name, "root bone moves %gm horizontally; root motion must be in place", max_horizontal)
				}

			}

		}

		if rigged == true {
			for _, obj := range a.ExportObjects {

				if obj.Type != "MESH" {
					continue
				}
				for _, g := range obj.VertexGroups {
					if group_names[g] == false {
						add(SeverityWarning, "SKIN005", obj.Name, "vertex group %q is not used by any exported vertex", g)
					}
				}

			}
		}
		sort.SliceStable(report.Diagnostics, func(i, j int) bool {

			if report.Diagnostics[i].Severity != report.Diagnostics[j].Severity {
				return report.Diagnostics[i].Severity == SeverityError
			} else if report.Diagnostics[i].Code != report.Diagnostics[j].Code {
				return report.Diagnostics[i].Code < report.Diagnostics[j].Code
			} else {
				return report.Diagnostics[i].Path < report.Diagnostics[j].Path
			}

		})
		return report

	} else {
		return report
	}

}

const (
	SeverityError   Severity = "error"
	SeverityWarning Severity = "warning"
)

var triangleLimits = map[string]int{
	"yorp":           30000,
	"garg":           50000,
	"robot":          30000,
	"vorticon_guard": 60000,
	"vorticon_grunt": 60000,
	"vorticon_ninja": 60000,
	"vorticon_woman": 60000,
}

var triangleMinimums = map[string]int{
	"yorp":           4000,
	"garg":           8000,
	"robot":          6000,
	"vorticon_guard": 8000,
	"vorticon_grunt": 8000,
	"vorticon_ninja": 8000,
	"vorticon_woman": 8000,
}
