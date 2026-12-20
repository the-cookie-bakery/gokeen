package assets

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

const StyleFormatVersion = 1

type StyleID string

// StyleLight maps a semantic light type (warm/cool/alien) to the materials used
// by hidden and visible light tiles for a style.
type StyleLight struct {
	HiddenMaterial  MaterialID `json:"hidden_material,omitempty"`
	VisibleMaterial MaterialID `json:"visible_material,omitempty"`
}

// Style describes one tileset/theme variant (for example commander keen 1,
// commander keen 2, the first-party arena, or shared base assets).
type Style struct {
	FormatVersion int                   `json:"format_version"`
	ID            StyleID               `json:"id"`
	Name          string                `json:"name"`
	Series        string                `json:"series"`
	Episode       int                   `json:"episode,omitempty"`
	Source        string                `json:"source,omitempty"`
	FallbackStyle StyleID               `json:"fallback_style,omitempty"`
	Tiles         map[string]MaterialID `json:"tiles,omitempty"`
	Lights        map[string]StyleLight `json:"lights,omitempty"`
}

func ValidStyleID(id string) bool {
	if id == "" {
		return false
	}
	for i, r := range id {
		switch {
		case r >= 'a' && r <= 'z':
		case r >= '0' && r <= '9':
		case r == '_' || r == '-':
			if i == 0 {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func LoadStyle(data []byte) (*Style, error) {
	var s Style
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&s); err != nil {
		return nil, fmt.Errorf("decode style: %w", err)
	}
	if err := s.Validate(); err != nil {
		return nil, err
	}
	return &s, nil
}

func LoadStyleFile(path string) (*Style, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	s, err := LoadStyle(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return s, nil
}

func (s *Style) Validate() error {
	if s == nil {
		return fmt.Errorf("nil style")
	}
	if s.FormatVersion != StyleFormatVersion {
		return fmt.Errorf("style %q: unsupported format version %d (want %d)", s.ID, s.FormatVersion, StyleFormatVersion)
	}
	if !ValidStyleID(string(s.ID)) {
		return fmt.Errorf("style has invalid id %q", s.ID)
	}
	if strings.TrimSpace(s.Name) == "" {
		return fmt.Errorf("style %q has empty name", s.ID)
	}
	if s.FallbackStyle != "" && !ValidStyleID(string(s.FallbackStyle)) {
		return fmt.Errorf("style %q has invalid fallback style %q", s.ID, s.FallbackStyle)
	}
	if s.FallbackStyle == s.ID {
		return fmt.Errorf("style %q falls back to itself", s.ID)
	}
	for kind, mat := range s.Tiles {
		if kind == "" || mat == "" {
			return fmt.Errorf("style %q has empty tile kind or material", s.ID)
		}
	}
	for lightType, light := range s.Lights {
		if lightType == "" {
			return fmt.Errorf("style %q has empty light type", s.ID)
		}
		if light.HiddenMaterial == "" && light.VisibleMaterial == "" {
			return fmt.Errorf("style %q light %q has no materials", s.ID, lightType)
		}
	}
	return nil
}

// StyleChain returns the style and its fallback chain in resolution order.
// Cycles are rejected during Pack.Validate.
func (p *Pack) StyleChain(id StyleID) []Style {
	if p == nil || id == "" {
		return nil
	}
	var out []Style
	seen := make(map[StyleID]bool)
	cur := id
	for cur != "" && !seen[cur] {
		style, ok := p.Styles[cur]
		if !ok {
			break
		}
		out = append(out, style)
		seen[cur] = true
		cur = style.FallbackStyle
	}
	return out
}

func (p *Pack) HasStyle(id string) bool {
	if p == nil {
		return false
	}
	_, ok := p.Styles[StyleID(id)]
	return ok
}

func (p *Pack) TileMaterial(styleID string, tileKind string) (MaterialID, bool) {
	for _, style := range p.StyleChain(StyleID(styleID)) {
		if mat, ok := style.Tiles[tileKind]; ok && mat != "" {
			return mat, true
		}
	}
	return "", false
}

func (p *Pack) LightMaterial(styleID string, lightType string, visible bool) (MaterialID, bool) {
	for _, style := range p.StyleChain(StyleID(styleID)) {
		if light, ok := style.Lights[lightType]; ok {
			mat := light.HiddenMaterial
			if visible {
				mat = light.VisibleMaterial
			}
			if mat != "" {
				return mat, true
			}
		}
	}
	return "", false
}

func (p *Pack) HasLightType(styleID string, lightType string) bool {
	for _, style := range p.StyleChain(StyleID(styleID)) {
		if _, ok := style.Lights[lightType]; ok {
			return true
		}
	}
	return false
}

func (p *Pack) validateStyles() error {
	var errs []error
	ids := make([]string, 0, len(p.Styles))
	for id := range p.Styles {
		ids = append(ids, string(id))
	}
	sort.Strings(ids)
	for _, rawID := range ids {
		id := StyleID(rawID)
		st := p.Styles[id]
		if st.ID != id {
			errs = append(errs, fmt.Errorf("style %q map key does not match ID %q", id, st.ID))
		}
		if err := st.Validate(); err != nil {
			errs = append(errs, err)
			continue
		}
		if st.FallbackStyle != "" {
			if _, ok := p.Styles[st.FallbackStyle]; !ok {
				errs = append(errs, fmt.Errorf("style %q references missing fallback style %q", id, st.FallbackStyle))
			}
		}
		seen := map[StyleID]bool{id: true}
		for cur := st.FallbackStyle; cur != ""; {
			if seen[cur] {
				errs = append(errs, fmt.Errorf("style %q has a fallback cycle", id))
				break
			}
			seen[cur] = true
			next, ok := p.Styles[cur]
			if !ok {
				break
			}
			cur = next.FallbackStyle
		}
		for kind, mat := range st.Tiles {
			if _, ok := p.Materials[mat]; !ok {
				errs = append(errs, fmt.Errorf("style %q tile %q references missing material %q", id, kind, mat))
			}
		}
		for lightType, light := range st.Lights {
			for _, mat := range []MaterialID{light.HiddenMaterial, light.VisibleMaterial} {
				if mat == "" {
					continue
				}
				if _, ok := p.Materials[mat]; !ok {
					errs = append(errs, fmt.Errorf("style %q light %q references missing material %q", id, lightType, mat))
				}
			}
		}
	}
	if len(errs) == 0 {
		return nil
	}
	msg := errs[0].Error()
	for _, err := range errs[1:] {
		msg += "; " + err.Error()
	}
	return fmt.Errorf("%s", msg)
}
