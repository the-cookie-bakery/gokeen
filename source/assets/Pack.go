package assets

import "gokeen/engine/animations"
import "crypto/sha256"
import "errors"
import "fmt"
import "maps"
import "math"
import "sort"

func (p *Pack) Clone() *Pack {

	c := NewPack()
	for k, v := range p.Meshes {

		v.Vertices = append([]Vertex(nil), v.Vertices...)
		v.Indices = append([]uint32(nil), v.Indices...)
		v.Submeshes = append([]Submesh(nil), v.Submeshes...)
		c.Meshes[k] = v

	}
	for k, v := range p.Materials {

		v.Layers = append([]MaterialLayer(nil), v.Layers...)
		c.Materials[k] = v

	}
	for k, v := range p.Textures {

		v.Data = append([]byte(nil), v.Data...)
		c.Textures[k] = v

	}
	for k, v := range p.Skeletons {

		v.Bones = append([]animations.Bone(nil), v.Bones...)
		c.Skeletons[k] = v

	}
	for k, v := range p.Clips {

		tracks := make([]animations.BoneTrack, len(v.Tracks))
		for i, t := range v.Tracks {

			t.Position = append([]animations.VectorKey(nil), t.Position...)
			t.Scale = append([]animations.VectorKey(nil), t.Scale...)
			t.Rotation = append([]animations.QuatKey(nil), t.Rotation...)
			tracks[i] = t

		}
		v.Tracks = tracks
		c.Clips[k] = v

	}
	for k, v := range p.Audio {

		v.PCM = append([]byte(nil), v.PCM...)
		c.Audio[k] = v

	}
	for k, v := range p.Styles {

		clone := v
		clone.Variants = maps.Clone(v.Variants)
		if v.Tiles != nil {

			clone.Tiles = make(map[string]MaterialID, len(v.Tiles))
			for tk, mat := range v.Tiles {
				clone.Tiles[tk] = mat
			}

		}
		if v.Lights != nil {

			clone.Lights = make(map[string]StyleLight, len(v.Lights))
			for lt, light := range v.Lights {
				clone.Lights[lt] = light
			}

		}
		c.Styles[k] = clone

	}
	return c

}

// StyleChain returns the style and its fallback chain in resolution order.
// Cycles are rejected during Pack.Validate.
func (p *Pack) StyleChain(id StyleID) []Style {

	if (p == nil || id == "") == false {

		var out []Style
		seen := make(map[StyleID]bool)
		cur := id
		for cur != "" && seen[cur] == false {

			style, ok := p.Styles[cur]
			if ok == false {
				break
			}
			out = append(out, style)
			seen[cur] = true
			cur = style.FallbackStyle

		}
		return out

	} else {
		return nil
	}

}

func (p *Pack) HasStyle(id string) bool {

	if p == nil {
		return false
	}
	_, ok := p.Styles[StyleID(id)]
	return ok

}

func (p *Pack) TileMaterial(styleID string, tile_kind string) (MaterialID, bool) {

	for _, style := range p.StyleChain(StyleID(styleID)) {
		if mat, ok := style.Tiles[tile_kind]; ok && mat != "" {
			return mat, true
		}
	}
	return "", false

}

func (p *Pack) LightMaterial(styleID string, light_type string, is_visible bool) (MaterialID, bool) {

	for _, style := range p.StyleChain(StyleID(styleID)) {
		if light, ok := style.Lights[light_type]; ok == true {

			mat := light.HiddenMaterial
			if is_visible == true {
				mat = light.VisibleMaterial
			}
			if mat != "" {
				return mat, true
			}

		}
	}
	return "", false

}

func (p *Pack) HasLightType(styleID string, light_type string) bool {

	for _, style := range p.StyleChain(StyleID(styleID)) {
		if _, ok := style.Lights[light_type]; ok == true {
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
			errs = append(errs, fmt.Errorf("assets.Pack.ValidateStyles: Style %q map key does not match ID %q", id, st.ID))
		}
		if err := st.Validate(); err != nil {

			errs = append(errs, err)
			continue

		}
		if st.FallbackStyle != "" {
			if _, ok := p.Styles[st.FallbackStyle]; ok == false {
				errs = append(errs, fmt.Errorf("assets.Pack.ValidateStyles: Style %q references missing fallback style %q", id, st.FallbackStyle))
			}
		}
		seen := map[StyleID]bool{id: true}
		for cur := st.FallbackStyle; cur != ""; {

			if seen[cur] == true {

				errs = append(errs, fmt.Errorf("assets.Pack.ValidateStyles: Style %q has a fallback cycle", id))
				break

			}
			seen[cur] = true
			next, ok := p.Styles[cur]
			if ok == false {
				break
			}
			cur = next.FallbackStyle

		}
		for kind, mat := range st.Tiles {
			if _, ok := p.Materials[mat]; ok == false {
				errs = append(errs, fmt.Errorf("assets.Pack.ValidateStyles: Style %q tile %q references missing material %q", id, kind, mat))
			}
		}
		for name, variant := range st.Variants {
			if _, ok := p.Meshes[variant.Mesh]; ok == false {
				errs = append(errs, fmt.Errorf("assets.Pack.ValidateStyles: Style %q variant %q references missing mesh %q", id, name, variant.Mesh))
			}
		}
		for light_type, light := range st.Lights {
			for _, mat := range []MaterialID{light.HiddenMaterial, light.VisibleMaterial} {

				if mat == "" {
					continue
				}
				if _, ok := p.Materials[mat]; ok == false {
					errs = append(errs, fmt.Errorf("assets.Pack.ValidateStyles: Style %q light %q references missing material %q", id, light_type, mat))
				}

			}
		}

	}
	if len(errs) != 0 {

		msg := errs[0].Error()
		for _, err := range errs[1:] {
			msg += "; " + err.Error()
		}
		return fmt.Errorf("%s", msg)

	} else {
		return nil
	}

}

type Pack struct {
	Meshes    map[MeshID]Mesh
	Materials map[MaterialID]Material
	Textures  map[TextureID]Texture
	Skeletons map[animations.SkeletonID]animations.Skeleton
	Clips     map[animations.ClipID]animations.Clip
	Audio     map[AudioClipID]AudioClip
	Styles    map[StyleID]Style
}

func NewPack() *Pack {
	return &Pack{
		Meshes:    make(map[MeshID]Mesh),
		Materials: make(map[MaterialID]Material),
		Textures:  make(map[TextureID]Texture),
		Skeletons: make(map[animations.SkeletonID]animations.Skeleton),
		Clips:     make(map[animations.ClipID]animations.Clip),
		Audio:     make(map[AudioClipID]AudioClip),
		Styles:    make(map[StyleID]Style),
	}
}

func (p *Pack) Validate() error {

	if p == nil {
		return errors.New("nil asset pack")
	}
	var errs []error
	for id, m := range p.Meshes {

		if id == "" {
			errs = append(errs, errors.New("mesh has empty ID"))
		}
		if m.ID != id {
			errs = append(errs, fmt.Errorf("assets.Pack.Validate: Mesh %q map key does not match ID %q", id, m.ID))
		}
		if m.Bounds.IsValid() == false || m.Bounds.Min.IsFinite() == false || m.Bounds.Max.IsFinite() == false {
			errs = append(errs, fmt.Errorf("assets.Pack.Validate: Mesh %q has invalid bounds", id))
		}
		for i, v := range m.Vertices {

			if v.Position.IsFinite() == false || v.Normal.IsFinite() == false {

				errs = append(errs, fmt.Errorf("assets.Pack.Validate: Mesh %q vertex %d is not finite", id, i))
				break

			}
			for _, w := range v.BoneWeights {
				if math.IsNaN(float64(w)) || math.IsInf(float64(w), 0) {

					errs = append(errs, fmt.Errorf("assets.Pack.Validate: Mesh %q vertex %d has invalid bone weight", id, i))
					break

				}
			}

		}
		for i, idx := range m.Indices {
			if int(idx) >= len(m.Vertices) {

				errs = append(errs, fmt.Errorf("assets.Pack.Validate: Mesh %q index %d references vertex %d of %d", id, i, idx, len(m.Vertices)))
				break

			}
		}
		if len(m.Indices)%3 != 0 {
			errs = append(errs, fmt.Errorf("assets.Pack.Validate: Mesh %q index count %d is not divisible by 3", id, len(m.Indices)))
		}
		var covered uint64
		for _, sm := range m.Submeshes {

			end := uint64(sm.IndexStart) + uint64(sm.IndexCount)
			if end > uint64(len(m.Indices)) {

				errs = append(errs, fmt.Errorf("assets.Pack.Validate: Mesh %q submesh exceeds index buffer", id))
				break

			}
			if sm.Material != "" {
				if _, ok := p.Materials[sm.Material]; ok == false {
					errs = append(errs, fmt.Errorf("assets.Pack.Validate: Mesh %q references missing material %q", id, sm.Material))
				}
			}
			covered += uint64(sm.IndexCount)

		}
		if len(m.Submeshes) > 0 && int(covered) > len(m.Indices) {
			errs = append(errs, fmt.Errorf("assets.Pack.Validate: Mesh %q submeshes overlap or exceed the index buffer", id))
		}
		if m.Skeleton != "" {

			skel, ok := p.Skeletons[m.Skeleton]
			if ok == false {
				errs = append(errs, fmt.Errorf("assets.Pack.Validate: Mesh %q references missing skeleton %q", id, m.Skeleton))
			} else {
				for vi, v := range m.Vertices {

					var sum float32
					for bi, bone_index := range v.BoneIndices {

						weight := v.BoneWeights[bi]
						if weight < 0 || weight > 1.0001 {

							errs = append(errs, fmt.Errorf("assets.Pack.Validate: Mesh %q vertex %d has invalid bone weight %v", id, vi, weight))
							break

						}
						if weight > 0 && int(bone_index) >= len(skel.Bones) {

							errs = append(errs, fmt.Errorf("assets.Pack.Validate: Mesh %q vertex %d references bone %d of %d", id, vi, bone_index, len(skel.Bones)))
							break

						}
						sum += weight

					}
					if sum > 1.001 {

						errs = append(errs, fmt.Errorf("assets.Pack.Validate: Mesh %q vertex %d bone weights sum to %v", id, vi, sum))
						break

					}

				}
			}

		}

	}
	for id, m := range p.Materials {

		if id == "" {
			errs = append(errs, errors.New("material has empty ID"))
		}
		if m.AlphaMode.valid() == false {
			errs = append(errs, fmt.Errorf("assets.Pack.Validate: Material %q has invalid alpha mode", id))
		}
		for i := range m.BaseColor {
			if finite32(m.BaseColor[i]) == false {

				errs = append(errs, fmt.Errorf("assets.Pack.Validate: Material %q base color is not finite", id))
				break

			}
		}
		for i, layer := range m.Layers {

			if layer.Blend.valid() == false {
				errs = append(errs, fmt.Errorf("assets.Pack.Validate: Material %q layer %d has invalid blend mode", id, i))
			}
			if layer.UVSet > 1 {
				errs = append(errs, fmt.Errorf("assets.Pack.Validate: Material %q layer %d uses unsupported UV set %d", id, i, layer.UVSet))
			}
			if layer.Texture != "" {
				if _, ok := p.Textures[layer.Texture]; ok == false {
					errs = append(errs, fmt.Errorf("assets.Pack.Validate: Material %q references missing texture %q", id, layer.Texture))
				}
			}

		}

	}
	for id, t := range p.Textures {

		if id == "" {
			errs = append(errs, errors.New("texture has empty ID"))
		}
		if t.Width == 0 || t.Height == 0 {
			errs = append(errs, fmt.Errorf("assets.Pack.Validate: Texture %q has zero dimensions", id))
		}
		if t.Format != TextureFormatPNG && t.Format != TextureFormatRGBA8 {
			errs = append(errs, fmt.Errorf("assets.Pack.Validate: Texture %q has unsupported format %d", id, t.Format))
		}
		if t.Format == TextureFormatRGBA8 && len(t.Data) != int(t.Width*t.Height*4) {
			errs = append(errs, fmt.Errorf("assets.Pack.Validate: Texture %q RGBA data size mismatch", id))
		}

	}
	if err := p.validateStyles(); err != nil {
		errs = append(errs, err)
	}
	for id, s := range p.Skeletons {

		if len(s.Bones) == 0 {
			errs = append(errs, fmt.Errorf("assets.Pack.Validate: Skeleton %q has no bones", id))
		}
		for i, b := range s.Bones {

			if b.Parent < -1 || b.Parent >= int32(i) {
				errs = append(errs, fmt.Errorf("assets.Pack.Validate: Skeleton %q bone %d has invalid parent %d", id, i, b.Parent))
			}
			if b.Local.IsFinite() == false || b.InverseBind.IsFinite() == false {
				errs = append(errs, fmt.Errorf("assets.Pack.Validate: Skeleton %q bone %d is not finite", id, i))
			}

		}

	}
	for id, c := range p.Clips {

		if c.Duration < 0 || finite32(c.Duration) == false {
			errs = append(errs, fmt.Errorf("assets.Pack.Validate: Clip %q has invalid duration", id))
		}
		for ti, track := range c.Tracks {

			if track.Bone < 0 {

				errs = append(errs, fmt.Errorf("assets.Pack.Validate: Clip %q track %d has negative bone index", id, ti))
				continue

			}
			if err := validateVectorKeys(track.Position); err != nil {
				errs = append(errs, fmt.Errorf("assets.Pack.Validate: Clip %q track %d position: %w", id, ti, err))
			}
			if err := validateVectorKeys(track.Scale); err != nil {
				errs = append(errs, fmt.Errorf("assets.Pack.Validate: Clip %q track %d scale: %w", id, ti, err))
			}
			if err := validateQuatKeys(track.Rotation); err != nil {
				errs = append(errs, fmt.Errorf("assets.Pack.Validate: Clip %q track %d rotation: %w", id, ti, err))
			}

		}

	}
	for id, a := range p.Audio {

		if id == "" {
			errs = append(errs, errors.New("audio clip has empty ID"))
		}
		if a.ID != id {
			errs = append(errs, fmt.Errorf("assets.Pack.Validate: Audio clip %q map key does not match ID %q", id, a.ID))
		}
		if a.Channels != 1 && a.Channels != 2 {
			errs = append(errs, fmt.Errorf("assets.Pack.Validate: Audio clip %q has unsupported channel count %d", id, a.Channels))
		}
		if a.Rate < 8000 || a.Rate > 192000 {
			errs = append(errs, fmt.Errorf("assets.Pack.Validate: Audio clip %q has invalid sample rate %d", id, a.Rate))
		}
		if len(a.PCM) == 0 || len(a.PCM)%(int(a.Channels)*2) != 0 {
			errs = append(errs, fmt.Errorf("assets.Pack.Validate: Audio clip %q has invalid PCM byte length %d", id, len(a.PCM)))
		}
		if a.Rate > 0 && a.Channels > 0 {

			seconds := float64(len(a.PCM)) / float64(int(a.Rate)*int(a.Channels)*2)
			if seconds > 60 {
				errs = append(errs, fmt.Errorf("assets.Pack.Validate: Audio clip %q is too long (%.1fs)", id, seconds))
			}

		}

	}
	_ = p.Clips
	return errors.Join(errs...)

}

const (
	PackMagic   = "GOKEENPK"
	PackVersion = 2

	headerSize = 8 + 4 + 4 + sha256.Size + 4
	entrySize  = 4 + 8 + 8
)

const (
	sectionMeshes sectionID = iota + 1
	sectionMaterials
	sectionTextures
	sectionSkeletons
	sectionClips
	sectionAudio
	sectionStyles
)
