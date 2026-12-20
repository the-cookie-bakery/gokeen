package assets

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

const SourceManifestVersion = 2

var validAssetCategories = map[string]bool{
	"character":   true,
	"enemy":       true,
	"item":        true,
	"block":       true,
	"special":     true,
	"tile":        true,
	"prop":        true,
	"door":        true,
	"light":       true,
	"ui":          true,
	"audio":       true,
	"environment": true,
	"effect":      true,
	"level":       true,
	"debug":       true,
}

type SourceManifest struct {
	FormatVersion int           `json:"format_version"`
	Style         string        `json:"style"`
	Assets        []SourceAsset `json:"assets"`
}

type SourceAsset struct {
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	Style    string `json:"style"`
	Category string `json:"category"`
	Group    string `json:"group"`
	Path     string `json:"path"`
	MeshID   string `json:"mesh_id,omitempty"`
}

func LoadSourceManifest(data []byte) (*SourceManifest, error) {
	var m SourceManifest
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&m); err != nil {
		return nil, fmt.Errorf("decode source manifest: %w", err)
	}
	if err := m.Validate(); err != nil {
		return nil, err
	}
	return &m, nil
}

func (m *SourceManifest) Validate() error {
	if m == nil {
		return errors.New("nil source manifest")
	}
	if m.FormatVersion != SourceManifestVersion {
		return fmt.Errorf("unsupported source manifest version %d (want %d)", m.FormatVersion, SourceManifestVersion)
	}
	if !ValidStyleID(m.Style) {
		return fmt.Errorf("source manifest has invalid style %q", m.Style)
	}
	seen := make(map[string]bool)
	for i, a := range m.Assets {
		if a.ID == "" {
			return fmt.Errorf("source asset %d has empty id", i)
		}
		if seen[a.ID] {
			return fmt.Errorf("duplicate source asset id %q", a.ID)
		}
		seen[a.ID] = true
		if a.Kind == "" || a.Path == "" {
			return fmt.Errorf("source asset %q is missing kind or path", a.ID)
		}
		if a.Style != m.Style {
			return fmt.Errorf("source asset %q style %q does not match manifest style %q", a.ID, a.Style, m.Style)
		}
		if !ValidStyleID(a.Style) {
			return fmt.Errorf("source asset %q has invalid style %q", a.ID, a.Style)
		}
		if !validAssetCategories[a.Category] {
			return fmt.Errorf("source asset %q has unknown category %q", a.ID, a.Category)
		}
		if strings.TrimSpace(a.Group) == "" {
			return fmt.Errorf("source asset %q has empty group", a.ID)
		}
		prefix := a.Style + "/" + a.Kind + "/" + a.Category + "/"
		if !strings.HasPrefix(a.ID, prefix) || len(a.ID) <= len(prefix) {
			return fmt.Errorf("source asset id %q must start with %q", a.ID, prefix)
		}
		if strings.HasPrefix(a.Path, "/") || strings.Contains(a.Path, "\\") || strings.Contains(a.Path, "..") {
			return fmt.Errorf("source asset %q has invalid relative path %q", a.ID, a.Path)
		}
	}
	return nil
}

func (m *SourceManifest) Marshal() ([]byte, error) {
	if err := m.Validate(); err != nil {
		return nil, err
	}
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}
