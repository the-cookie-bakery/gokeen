package assets

import "gokeen/engine/animations"
import "fmt"

type Store struct {
	pack *Pack
}

func NewStore(p *Pack) (*Store, error) {

	if err := p.Validate(); err == nil {
		return &Store{pack: p}, nil
	} else {
		return nil, err
	}

}

func (s *Store) Pack() *Pack {

	if s == nil {
		return nil
	}
	return s.pack

}

func (s *Store) Mesh(id MeshID) (Mesh, error) {

	if (s == nil || s.pack == nil) == false {

		m, ok := s.pack.Meshes[id]
		if ok == true {
			return m, nil
		} else {
			return Mesh{}, fmt.Errorf("assets.Store.Mesh: Mesh %q: %w", id, ErrAssetNotFound)
		}

	} else {
		return Mesh{}, fmt.Errorf("assets.Store.Mesh: Mesh %q: %w", id, ErrNoStore)
	}

}

func (s *Store) Material(id MaterialID) (Material, error) {

	if (s == nil || s.pack == nil) == false {

		m, ok := s.pack.Materials[id]
		if ok == true {
			return m, nil
		} else {
			return Material{}, fmt.Errorf("assets.Store.Material: Material %q: %w", id, ErrAssetNotFound)
		}

	} else {
		return Material{}, fmt.Errorf("assets.Store.Material: Material %q: %w", id, ErrNoStore)
	}

}

func (s *Store) Texture(id TextureID) (Texture, error) {

	if (s == nil || s.pack == nil) == false {

		t, ok := s.pack.Textures[id]
		if ok == true {
			return t, nil
		} else {
			return Texture{}, fmt.Errorf("assets.Store.Texture: Texture %q: %w", id, ErrAssetNotFound)
		}

	} else {
		return Texture{}, fmt.Errorf("assets.Store.Texture: Texture %q: %w", id, ErrNoStore)
	}

}

func (s *Store) Skeleton(id animations.SkeletonID) (animations.Skeleton, error) {

	if (s == nil || s.pack == nil) == false {

		v, ok := s.pack.Skeletons[id]
		if ok == true {
			return v, nil
		} else {
			return animations.Skeleton{}, fmt.Errorf("assets.Store.Skeleton: Skeleton %q: %w", id, ErrAssetNotFound)
		}

	} else {
		return animations.Skeleton{}, fmt.Errorf("assets.Store.Skeleton: Skeleton %q: %w", id, ErrNoStore)
	}

}

func (s *Store) Clip(id animations.ClipID) (animations.Clip, error) {

	if (s == nil || s.pack == nil) == false {

		v, ok := s.pack.Clips[id]
		if ok == true {
			return v, nil
		} else {
			return animations.Clip{}, fmt.Errorf("assets.Store.Clip: Clip %q: %w", id, ErrAssetNotFound)
		}

	} else {
		return animations.Clip{}, fmt.Errorf("assets.Store.Clip: Clip %q: %w", id, ErrNoStore)
	}

}

func (s *Store) Audio(id AudioClipID) (AudioClip, error) {

	if (s == nil || s.pack == nil) == false {

		v, ok := s.pack.Audio[id]
		if ok == true {
			return v, nil
		} else {
			return AudioClip{}, fmt.Errorf("assets.Store.Audio: Audio clip %q: %w", id, ErrAssetNotFound)
		}

	} else {
		return AudioClip{}, fmt.Errorf("assets.Store.Audio: Audio clip %q: %w", id, ErrNoStore)
	}

}
