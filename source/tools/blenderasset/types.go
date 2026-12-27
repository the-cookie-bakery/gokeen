// Package blenderasset extracts, lints, and compiles Blender-authored assets
// directly into runtime asset pack records. The .blend file is the sole
// editable source; no glTF or loose texture files are generated.
package blenderasset

import (
	"encoding/json"
	"fmt"
	"regexp"
)

const ManifestTextName = "gokeen.asset.json"
const ManifestFormatVersion = 1

var namePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// Manifest is stored in the blend as a Text datablock named gokeen.asset.json.
type Manifest struct {
	FormatVersion int                         `json:"format_version"`
	Asset         string                      `json:"asset"`
	Style         string                      `json:"style"`
	Category      string                      `json:"category"`
	Group         string                      `json:"group"`
	Blender       string                      `json:"blender,omitempty"`
	Rig           RigManifest                 `json:"rig"`
	Clips         map[string]ClipManifest     `json:"clips"`
	Materials     map[string]MaterialManifest `json:"materials"`
	Extra         map[string]json.RawMessage  `json:"-"`
}

type RigManifest struct {
	Body   string    `json:"body"`
	Legs   []LegRole `json:"legs"`
	Eyes   []EyeRole `json:"eyes"`
	Arms   []ArmRole `json:"arms,omitempty"`
	Jaw    string    `json:"jaw,omitempty"`
	Head   string    `json:"head,omitempty"`
	Weapon string    `json:"weapon,omitempty"`
}

type LegRole struct {
	Hip  string  `json:"hip"`
	Knee string  `json:"knee"`
	End  string  `json:"end"`
	Foot string  `json:"foot,omitempty"`
	Side float32 `json:"side"`
}

type EyeRole struct {
	Pivot  string     `json:"pivot"`
	Gaze   string     `json:"gaze"`
	Origin [3]float32 `json:"origin,omitempty"`
	Side   float32    `json:"side,omitempty"`
}

type ArmRole struct {
	Upper string  `json:"upper"`
	Lower string  `json:"lower,omitempty"`
	Hand  string  `json:"hand,omitempty"`
	Side  float32 `json:"side"`
}

type ClipManifest struct {
	Loop bool `json:"loop"`
}

type MaterialManifest struct {
	Albedo      string     `json:"albedo"`
	Surface     string     `json:"surface"`
	BaseColor   [4]float32 `json:"base_color,omitempty"`
	Specular    [3]float32 `json:"specular,omitempty"`
	Shininess   float32    `json:"shininess,omitempty"`
	Emissive    [3]float32 `json:"emissive,omitempty"`
	AlphaMode   string     `json:"alpha_mode,omitempty"`
	AlphaCutoff float32    `json:"alpha_cutoff,omitempty"`
	DoubleSided bool       `json:"double_sided,omitempty"`
}

func (m *Manifest) UnmarshalJSON(data []byte) error {
	type alias Manifest
	var a alias
	if err := json.Unmarshal(data, &a); err != nil {
		return err
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	known := map[string]bool{
		"format_version": true, "asset": true, "style": true, "category": true,
		"group": true, "blender": true, "rig": true, "clips": true, "materials": true,
	}
	for k, v := range raw {
		if !known[k] {
			if a.Extra == nil {
				a.Extra = make(map[string]json.RawMessage)
			}
			a.Extra[k] = v
		}
	}
	*m = Manifest(a)
	return nil
}

// Capture is the temporary data produced by the Blender extractor. It is
// never written into the repository or loaded by the game.
type Capture struct {
	BlenderVersion string                     `json:"blender_version"`
	Asset          string                     `json:"asset"`
	ManifestRaw    string                     `json:"manifest_raw,omitempty"`
	ManifestFound  bool                       `json:"manifest_found"`
	Audit          Audit                      `json:"audit"`
	Meshes         []CaptureMesh              `json:"meshes"`
	Armature       *CaptureArmature           `json:"armature,omitempty"`
	Clips          []CaptureClip              `json:"clips,omitempty"`
	Materials      map[string]CaptureMaterial `json:"materials"`
	Images         map[string]CaptureImage    `json:"images"`
}

type Audit struct {
	SceneNames            []string      `json:"scene_names"`
	ActiveScene           string        `json:"active_scene"`
	BlendFilePath         string        `json:"blend_file_path"`
	LinkedLibraries       []string      `json:"linked_libraries"`
	UnitSystem            string        `json:"unit_system"`
	UnitScale             float64       `json:"unit_scale"`
	FPS                   float64       `json:"fps"`
	CollectionNames       []string      `json:"collection_names"`
	ExportCollection      string        `json:"export_collection"`
	ExportCollectionFound bool          `json:"export_collection_found"`
	ExportObjects         []AuditObject `json:"export_objects"`
	AllObjectNames        []string      `json:"all_object_names"`
	ActionNames           []string      `json:"action_names"`
	MaterialNames         []string      `json:"material_names"`
	ImageNames            []string      `json:"image_names"`
	TextNames             []string      `json:"text_names"`
	AnimationClipNames    []string      `json:"animation_clip_names"`
}

type AuditObject struct {
	Name          string     `json:"name"`
	Type          string     `json:"type"`
	Parent        string     `json:"parent"`
	Location      [3]float64 `json:"location"`
	Rotation      [3]float64 `json:"rotation"`
	Scale         [3]float64 `json:"scale"`
	Modifiers     []string   `json:"modifiers,omitempty"`
	Constraints   int        `json:"constraints,omitempty"`
	HasShapeKeys  bool       `json:"has_shape_keys,omitempty"`
	MaterialSlots []string   `json:"material_slots,omitempty"`
	VertexGroups  []string   `json:"vertex_groups,omitempty"`
	UVLayers      []string   `json:"uv_layers,omitempty"`
	Collections   []string   `json:"collections,omitempty"`
}

type CaptureMesh struct {
	Object   string          `json:"object"`
	Material string          `json:"material"`
	Vertices []CaptureVertex `json:"vertices"`
	Indices  []uint32        `json:"indices"`
}

type CaptureVertex struct {
	Position [3]float32      `json:"position"`
	Normal   [3]float32      `json:"normal"`
	UV0      [2]float32      `json:"uv0"`
	UV1      [2]float32      `json:"uv1"`
	Color    [4]uint8        `json:"color"`
	Groups   []CaptureWeight `json:"groups"`
}

type CaptureWeight struct {
	Name   string  `json:"name"`
	Weight float32 `json:"weight"`
}

type CaptureArmature struct {
	Object string        `json:"object"`
	Bones  []CaptureBone `json:"bones"`
}

type CaptureBone struct {
	Name   string    `json:"name"`
	Parent string    `json:"parent"`
	Deform bool      `json:"deform"`
	Matrix []float64 `json:"matrix"` // Blender armature-space, row-major
}

type CaptureClip struct {
	Action string         `json:"action"`
	FPS    float64        `json:"fps"`
	Start  float64        `json:"start"`
	End    float64        `json:"end"`
	Frames []CaptureFrame `json:"frames"`
}

type CaptureFrame struct {
	Frame    float64     `json:"frame"`
	Matrices [][]float64 `json:"matrices"` // [bone][16], Blender armature-space row-major
}

type CaptureMaterial struct {
	Images        []string `json:"images,omitempty"`
	NodeTypes     []string `json:"node_types,omitempty"`
	HasPrincipled bool     `json:"has_principled"`
}

type CaptureImage struct {
	Packed     bool   `json:"packed"`
	Width      int    `json:"width"`
	Height     int    `json:"height"`
	File       string `json:"file,omitempty"`
	FileFormat string `json:"file_format,omitempty"`
	Colorspace string `json:"colorspace,omitempty"`
	Size       int    `json:"size"`
	Source     string `json:"source,omitempty"`
}

func (m *Manifest) ValidateIdentity() error {
	if m.FormatVersion != ManifestFormatVersion {
		return fmt.Errorf("unsupported manifest format_version %d (want %d)", m.FormatVersion, ManifestFormatVersion)
	}
	if !namePattern.MatchString(m.Asset) {
		return fmt.Errorf("asset %q must be snake_case", m.Asset)
	}
	if m.Style != "shared" {
		return fmt.Errorf("style must be shared for shared enemy assets, got %q", m.Style)
	}
	if m.Category != "enemy" {
		return fmt.Errorf("category must be enemy, got %q", m.Category)
	}
	if m.Group == "" {
		return fmt.Errorf("group is empty")
	}
	if len(m.Clips) == 0 {
		return fmt.Errorf("no clips declared")
	}
	if len(m.Materials) == 0 {
		return fmt.Errorf("no materials declared")
	}
	return nil
}
