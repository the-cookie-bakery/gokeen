package assets

import "fmt"
import "strings"

// Style describes one tileset/theme variant (for example commander keen 1,
// commander keen 2, the first-party arena, or shared base assets).
type Style struct {
	FormatVersion int                     `json:"format_version"`
	ID            StyleID                 `json:"id"`
	Name          string                  `json:"name"`
	Series        string                  `json:"series"`
	Episode       int                     `json:"episode,omitempty"`
	Source        string                  `json:"source,omitempty"`
	FallbackStyle StyleID                 `json:"fallback_style,omitempty"`
	Tiles         map[string]MaterialID   `json:"tiles,omitempty"`
	Variants      map[string]StyleVariant `json:"variants,omitempty"`
	Lights        map[string]StyleLight   `json:"lights,omitempty"`
}

func (s *Style) Validate() error {

	if s == nil {
		return fmt.Errorf("assets.Style.Validate: Nil style")
	}
	if s.FormatVersion != StyleFormatVersion {
		return fmt.Errorf("assets.Style.Validate: Style %q: unsupported format version %d (want %d)", s.ID, s.FormatVersion, StyleFormatVersion)
	} else if ValidStyleID(string(s.ID)) == false {
		return fmt.Errorf("assets.Style.Validate: Style has invalid id %q", s.ID)
	} else if strings.TrimSpace(s.Name) == "" {
		return fmt.Errorf("assets.Style.Validate: Style %q has empty name", s.ID)
	} else if s.FallbackStyle != "" && ValidStyleID(string(s.FallbackStyle)) == false {
		return fmt.Errorf("assets.Style.Validate: Style %q has invalid fallback style %q", s.ID, s.FallbackStyle)
	} else if s.FallbackStyle == s.ID {
		return fmt.Errorf("assets.Style.Validate: Style %q falls back to itself", s.ID)
	} else {

		for kind, mat := range s.Tiles {
			if kind == "" || mat == "" {
				return fmt.Errorf("assets.Style.Validate: Style %q has empty tile kind or material", s.ID)
			}
		}
		for name, variant := range s.Variants {
			if ValidStyleID(name) == false || variant.Mesh == "" || variant.Group == "" || s.Tiles[variant.Kind] == "" {
				return fmt.Errorf("assets.Style.Validate: Style %q has invalid tile variant %q", s.ID, name)
			}
		}
		for light_type, light := range s.Lights {

			if light_type == "" {
				return fmt.Errorf("assets.Style.Validate: Style %q has empty light type", s.ID)
			} else if light.HiddenMaterial == "" && light.VisibleMaterial == "" {
				return fmt.Errorf("assets.Style.Validate: Style %q light %q has no materials", s.ID, light_type)
			}

		}
		return nil

	}

}

const StyleFormatVersion = 1
