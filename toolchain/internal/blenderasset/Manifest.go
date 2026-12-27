package blenderasset

import "encoding/json"
import "fmt"
import "strings"

func ParseManifest(c *Capture) (*Manifest, []Diagnostic) {

	var diags []Diagnostic
	if c.ManifestFound == false {

		diags = append(diags, Diagnostic{SeverityError, "MANIFEST001", "", "blend is missing Text datablock gokeen.asset.json"})
		return nil, diags

	}
	var m Manifest
	dec := json.NewDecoder(strings.NewReader(c.ManifestRaw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err == nil {

		if err := m.ValidateIdentity(); err != nil {
			diags = append(diags, Diagnostic{SeverityError, "MANIFEST003", "", err.Error()})
		}
		return &m, diags

	} else {
		return nil, append(diags, Diagnostic{SeverityError, "MANIFEST002", "", "decode gokeen.asset.json: " + err.Error()})
	}

}

// Manifest is stored in the blend as a Text datablock named gokeen.asset.json.
type Manifest struct {
	FormatVersion int                         `json:"format_version"`
	Asset         string                      `json:"asset"`
	Style         string                      `json:"style"`
	Category      string                      `json:"category"`
	Group         string                      `json:"group"`
	Profile       string                      `json:"profile,omitempty"`
	Blender       string                      `json:"blender,omitempty"`
	Source        string                      `json:"source,omitempty"`
	Metadata      map[string]string           `json:"metadata,omitempty"`
	MeshID        string                      `json:"mesh_id,omitempty"`
	MeshName      string                      `json:"mesh_name,omitempty"`
	SkeletonID    string                      `json:"skeleton_id,omitempty"`
	Rig           RigManifest                 `json:"rig,omitempty"`
	Clips         map[string]ClipManifest     `json:"clips,omitempty"`
	Materials     map[string]MaterialManifest `json:"materials"`
	Extra         map[string]json.RawMessage  `json:"-"`
}

// LintProfile returns the asset-class validation profile used for this asset.
func (m *Manifest) LintProfile() string {

	if m == nil {
		return ""
	}
	if m.Profile == "" {
		switch m.Category {

		case "enemy":
			return "enemy"

		case "character":
			return "character"

		case "item":
			return "item"

		case "block":
			return "block"

		default:
			return "prop"

		}
	} else {
		return m.Profile
	}

}

func (m *Manifest) UnmarshalJSON(data []byte) error {

	type alias Manifest
	var a alias
	if err := json.Unmarshal(data, &a); err == nil {

		var raw map[string]json.RawMessage
		if err := json.Unmarshal(data, &raw); err == nil {

			known := map[string]bool{
				"format_version": true, "asset": true, "style": true, "category": true,
				"group": true, "profile": true, "blender": true, "source": true,
				"metadata": true, "mesh_id": true, "mesh_name": true, "skeleton_id": true,
				"rig": true, "clips": true, "materials": true,
			}
			for k, v := range raw {
				if known[k] == false {

					if a.Extra == nil {
						a.Extra = make(map[string]json.RawMessage)
					}
					a.Extra[k] = v

				}
			}
			*m = Manifest(a)
			return nil

		} else {
			return err
		}

	} else {
		return err
	}

}

func (m *Manifest) ValidateIdentity() error {

	if m.FormatVersion != ManifestFormatVersion {
		return fmt.Errorf("blenderasset.Manifest.ValidateIdentity: Unsupported manifest format_version %d (want %d)", m.FormatVersion, ManifestFormatVersion)
	} else if namePattern.MatchString(m.Asset) == false {
		return fmt.Errorf("blenderasset.Manifest.ValidateIdentity: Asset %q must be snake_case", m.Asset)
	} else if stylePattern.MatchString(m.Style) == false {
		return fmt.Errorf("blenderasset.Manifest.ValidateIdentity: Style %q is invalid", m.Style)
	} else if validCategories[m.Category] == false {
		return fmt.Errorf("blenderasset.Manifest.ValidateIdentity: Category %q is invalid", m.Category)
	} else if m.Profile != "" && validProfiles[m.Profile] == false {
		return fmt.Errorf("blenderasset.Manifest.ValidateIdentity: Profile %q is invalid", m.Profile)
	} else if m.Group == "" {
		return fmt.Errorf("blenderasset.Manifest.ValidateIdentity: Group is empty")
	} else if len(m.Materials) == 0 {
		return fmt.Errorf("blenderasset.Manifest.ValidateIdentity: No materials declared")
	} else if m.MeshID != "" && strings.Contains(m.MeshID, "/mesh/") == false {
		return fmt.Errorf("blenderasset.Manifest.ValidateIdentity: mesh_id %q must contain /mesh/", m.MeshID)
	} else if m.SkeletonID != "" && strings.Contains(m.SkeletonID, "/skeleton/") == false {
		return fmt.Errorf("blenderasset.Manifest.ValidateIdentity: skeleton_id %q must contain /skeleton/", m.SkeletonID)
	} else if m.LintProfile() == "enemy" && len(m.Clips) == 0 {
		return fmt.Errorf("blenderasset.Manifest.ValidateIdentity: No clips declared")
	} else {

		for key, value := range m.Metadata {

			if namePattern.MatchString(key) == false {
				return fmt.Errorf("blenderasset.Manifest.ValidateIdentity: Metadata key %q must be snake_case", key)
			} else if value == "" {
				return fmt.Errorf("blenderasset.Manifest.ValidateIdentity: Metadata %q is empty", key)
			}

		}
		return nil

	}

}
