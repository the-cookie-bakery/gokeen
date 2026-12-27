package assets

import "encoding/json"
import "errors"
import "fmt"
import "strings"

type SourceManifest struct {
	FormatVersion int           `json:"format_version"`
	Style         string        `json:"style"`
	Assets        []SourceAsset `json:"assets"`
}

func (m *SourceManifest) Validate() error {

	if m == nil {
		return errors.New("nil source manifest")
	}
	if m.FormatVersion != SourceManifestVersion {
		return fmt.Errorf("assets.SourceManifest.Validate: Unsupported source manifest version %d (want %d)", m.FormatVersion, SourceManifestVersion)
	} else if ValidStyleID(m.Style) == false {
		return fmt.Errorf("assets.SourceManifest.Validate: Source manifest has invalid style %q", m.Style)
	} else {

		seen := make(map[string]bool)
		for i, a := range m.Assets {

			if a.ID == "" {
				return fmt.Errorf("assets.SourceManifest.Validate: Source asset %d has empty id", i)
			} else if seen[a.ID] == true {
				return fmt.Errorf("assets.SourceManifest.Validate: Duplicate source asset id %q", a.ID)
			} else {

				seen[a.ID] = true
				if a.Kind == "" || a.Path == "" {
					return fmt.Errorf("assets.SourceManifest.Validate: Source asset %q is missing kind or path", a.ID)
				} else if a.Style != m.Style {
					return fmt.Errorf("assets.SourceManifest.Validate: Source asset %q style %q does not match manifest style %q", a.ID, a.Style, m.Style)
				} else if ValidStyleID(a.Style) == false {
					return fmt.Errorf("assets.SourceManifest.Validate: Source asset %q has invalid style %q", a.ID, a.Style)
				} else if validAssetCategories[a.Category] == false {
					return fmt.Errorf("assets.SourceManifest.Validate: Source asset %q has unknown category %q", a.ID, a.Category)
				} else if strings.TrimSpace(a.Group) == "" {
					return fmt.Errorf("assets.SourceManifest.Validate: Source asset %q has empty group", a.ID)
				} else {

					prefix := a.Style + "/" + a.Kind + "/" + a.Category + "/"
					if strings.HasPrefix(a.ID, prefix) == false || len(a.ID) <= len(prefix) {
						return fmt.Errorf("assets.SourceManifest.Validate: Source asset id %q must start with %q", a.ID, prefix)
					} else if strings.HasPrefix(a.Path, "/") || strings.Contains(a.Path, "\\") || strings.Contains(a.Path, "..") {
						return fmt.Errorf("assets.SourceManifest.Validate: Source asset %q has invalid relative path %q", a.ID, a.Path)
					}

				}

			}

		}
		return nil

	}

}

func (m *SourceManifest) Marshal() ([]byte, error) {

	if err := m.Validate(); err == nil {

		data, err := json.MarshalIndent(m, "", "\t")
		if err == nil {
			return append(data, '\n'), nil
		} else {
			return nil, err
		}

	} else {
		return nil, err
	}

}
