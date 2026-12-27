package assets

import "bytes"
import "crypto/sha256"
import "encoding/binary"
import "encoding/json"
import "errors"
import "fmt"
import "sort"

func ReadPack(data []byte) (*Pack, error) {

	if len(data) < headerSize {
		return nil, fmt.Errorf("assets.ReadPack: Asset pack too small: %d bytes", len(data))
	} else if string(data[:8]) != PackMagic {
		return nil, fmt.Errorf("assets.ReadPack: Bad asset pack magic %q", data[:8])
	} else if v := binary.LittleEndian.Uint32(data[8:12]); v != PackVersion {
		return nil, fmt.Errorf("assets.ReadPack: Unsupported asset pack version %d", v)
	} else {

		hash := data[16 : 16+sha256.Size]
		count := binary.LittleEndian.Uint32(data[48:52])
		if count <= 32 {

			table_end := uint64(headerSize) + uint64(count)*entrySize
			if table_end <= uint64(len(data)) {

				type entry struct {
					id     sectionID
					offset uint64
					size   uint64
				}
				entries := make([]entry, 0, count)
				seen := make(map[sectionID]bool)
				for i := uint32(0); i < count; i++ {

					base := uint64(headerSize) + uint64(i)*entrySize
					e := entry{
						id:     sectionID(binary.LittleEndian.Uint32(data[base : base+4])),
						offset: binary.LittleEndian.Uint64(data[base+4 : base+12]),
						size:   binary.LittleEndian.Uint64(data[base+12 : base+20]),
					}
					if seen[e.id] == false {

						seen[e.id] = true
						if (e.offset < table_end || e.offset+e.size > uint64(len(data))) == false {
							entries = append(entries, e)
						} else {
							return nil, fmt.Errorf("assets.ReadPack: Section %d out of bounds", e.id)
						}

					} else {
						return nil, fmt.Errorf("assets.ReadPack: Duplicate asset pack section %d", e.id)
					}

				}
				hash_check := sha256.New()
				ordered := append([]entry(nil), entries...)
				sort.Slice(ordered, func(i, j int) bool { return ordered[i].id < ordered[j].id })
				for _, e := range ordered {

					var idbuf [4]byte
					binary.LittleEndian.PutUint32(idbuf[:], uint32(e.id))
					hash_check.Write(idbuf[:])
					hash_check.Write(data[e.offset : e.offset+e.size])

				}
				if bytes.Equal(hash, hash_check.Sum(nil)) == true {

					p := NewPack()
					for _, e := range entries {

						payload := data[e.offset : e.offset+e.size]
						d := &decoder{buf: payload}
						switch e.id {

						case sectionMeshes:
							n := d.count()
							for i := 0; i < n && d.err == nil; i++ {

								m := decodeMesh(d)
								if _, ok := p.Meshes[m.ID]; ok == false {
									p.Meshes[m.ID] = m
								} else {
									return nil, fmt.Errorf("assets.ReadPack: Duplicate mesh %q", m.ID)
								}

							}

						case sectionMaterials:
							n := d.count()
							for i := 0; i < n && d.err == nil; i++ {

								m := decodeMaterial(d)
								if _, ok := p.Materials[m.ID]; ok == false {
									p.Materials[m.ID] = m
								} else {
									return nil, fmt.Errorf("assets.ReadPack: Duplicate material %q", m.ID)
								}

							}

						case sectionTextures:
							n := d.count()
							for i := 0; i < n && d.err == nil; i++ {

								t := decodeTexture(d)
								if _, ok := p.Textures[t.ID]; ok == false {
									p.Textures[t.ID] = t
								} else {
									return nil, fmt.Errorf("assets.ReadPack: Duplicate texture %q", t.ID)
								}

							}

						case sectionSkeletons:
							n := d.count()
							for i := 0; i < n && d.err == nil; i++ {

								s := decodeSkeleton(d)
								if _, ok := p.Skeletons[s.ID]; ok == false {
									p.Skeletons[s.ID] = s
								} else {
									return nil, fmt.Errorf("assets.ReadPack: Duplicate skeleton %q", s.ID)
								}

							}

						case sectionClips:
							n := d.count()
							for i := 0; i < n && d.err == nil; i++ {

								c := decodeClip(d)
								if _, ok := p.Clips[c.ID]; ok == false {
									p.Clips[c.ID] = c
								} else {
									return nil, fmt.Errorf("assets.ReadPack: Duplicate clip %q", c.ID)
								}

							}

						case sectionAudio:
							n := d.count()
							for i := 0; i < n && d.err == nil; i++ {

								a := decodeAudio(d)
								if _, ok := p.Audio[a.ID]; ok == false {
									p.Audio[a.ID] = a
								} else {
									return nil, fmt.Errorf("assets.ReadPack: Duplicate audio clip %q", a.ID)
								}

							}

						case sectionStyles:
							var styles []Style
							if err := json.Unmarshal(payload, &styles); err == nil {

								for _, style := range styles {

									if _, ok := p.Styles[style.ID]; ok == false {
										p.Styles[style.ID] = style
									} else {
										return nil, fmt.Errorf("assets.ReadPack: Duplicate style %q", style.ID)
									}

								}
								d.off = len(payload)

							} else {
								return nil, fmt.Errorf("assets.ReadPack: Decode styles: %w", err)
							}

						default:
							continue

						}
						if d.err != nil {
							return nil, fmt.Errorf("assets.ReadPack: Decode section %d: %w", e.id, d.err)
						} else if d.off != len(payload) {
							return nil, fmt.Errorf("assets.ReadPack: Section %d has %d trailing bytes", e.id, len(payload)-d.off)
						}

					}
					if err := p.Validate(); err == nil {
						return p, nil
					} else {
						return nil, err
					}

				} else {
					return nil, errors.New("asset pack content hash mismatch")
				}

			} else {
				return nil, errors.New("asset pack section table truncated")
			}

		} else {
			return nil, fmt.Errorf("assets.ReadPack: Too many asset pack sections: %d", count)
		}

	}

}
