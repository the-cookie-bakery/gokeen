package levels

import "encoding/json"
import "errors"
import "fmt"
import "io/fs"
import "os"
import "path/filepath"
import "sort"
import "strings"

// Library resolves levels from a filesystem directory with embedded fallback.
// The project keeps editable levels in source/levels/data; standalone builds
// still fall back to the copies compiled into the binary.
type Library struct {
	Dir      string
	Resolver AssetResolver
	Registry *Registry
}

func NewLibrary(dir string, resolver AssetResolver) *Library {

	if dir == "" {
		dir = DefaultDir()
	}
	return &Library{Dir: dir, Resolver: resolver, Registry: BuiltinRegistry()}

}

func (l *Library) Path(id LevelID) string {
	return filepath.Join(l.Dir, string(id)+".json")
}

// List returns levels found on disk merged with any embedded-only levels.
func (l *Library) List() ([]Summary, error) {

	if l == nil {
		return nil, errors.New("nil level library")
	}
	seen := make(map[string]bool)
	var out []Summary
	if entries, err := os.ReadDir(l.Dir); err == nil {
		for _, entry := range entries {

			if entry.IsDir() || strings.HasSuffix(entry.Name(), ".json") == false {
				continue
			}
			id := strings.TrimSuffix(entry.Name(), ".json")
			seen[id] = true
			path := filepath.Join(l.Dir, entry.Name())
			summary := Summary{ID: LevelID(id), Name: id, Path: path}
			data, err := os.ReadFile(path)
			if err == nil {

				var lvl Level
				if err = json.Unmarshal(data, &lvl); err == nil {

					summary.Name = lvl.Name
					summary.Style = lvl.Style
					if lvl.ID != LevelID(id) {
						summary.Error = fmt.Sprintf("file name %s.json does not match level id %q", id, lvl.ID)
					}

				} else {
					summary.Error = err.Error()
				}

			} else {
				summary.Error = err.Error()
			}
			out = append(out, summary)

		}
	} else if errors.Is(err, fs.ErrNotExist) == false {
		return nil, err
	}
	if entries, err := fs.ReadDir(EmbeddedLevelFiles(), "data"); err == nil {
		for _, entry := range entries {

			id := strings.TrimSuffix(entry.Name(), ".json")
			if strings.HasSuffix(entry.Name(), ".json") && seen[id] == false {

				summary := Summary{ID: LevelID(id), Name: id, Embedded: true}
				if data, err := EmbeddedLevelData(LevelID(id)); err == nil {

					var lvl Level
					if json.Unmarshal(data, &lvl) == nil {

						summary.Name = lvl.Name
						summary.Style = lvl.Style

					}

				}
				out = append(out, summary)

			}

		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil

}

// Load reads a level from the editable directory, falling back to the
// embedded copy. It returns the validated level and the raw JSON bytes (used
// for LAN transfer).
func (l *Library) Load(id LevelID) (*Level, []byte, error) {

	if l == nil {
		return nil, nil, errors.New("nil level library")
	}
	if ValidLevelName(string(id)) == true {

		path := l.Path(id)
		data, err := os.ReadFile(path)
		if err == nil {

			lvl, lerr := Load(data, l.Resolver, l.Registry)
			if lerr != nil {
				return nil, nil, lerr
			} else if lvl.ID != id {
				return nil, nil, fmt.Errorf("levels.Library.Load: Level file %s declares id %q", path, lvl.ID)
			} else {
				return lvl, data, nil
			}

		}
		if errors.Is(err, fs.ErrNotExist) == true {

			data, err = EmbeddedLevelData(id)
			if err == nil {

				lvl, lerr := Load(data, l.Resolver, l.Registry)
				if lerr == nil {
					return lvl, data, nil
				} else {
					return nil, nil, lerr
				}

			} else {
				return nil, nil, err
			}

		} else {
			return nil, nil, err
		}

	} else {
		return nil, nil, fmt.Errorf("levels.Library.Load: Invalid level id %q", id)
	}

}

// LoadBytes validates an in-memory level document (e.g. received from a LAN
// host) using the shared resolver and registry.
func (l *Library) LoadBytes(data []byte) (*Level, error) {

	if l == nil {
		return nil, errors.New("nil level library")
	}
	return Load(data, l.Resolver, l.Registry)

}

// Save validates and atomically writes the level to <Dir>/<id>.json.
func (l *Library) Save(level *Level) error {

	if l == nil || level == nil {
		return errors.New("nil library or level")
	} else {
		if ValidLevelName(string(level.ID)) == false {
			return fmt.Errorf("levels.Library.Save: Invalid level id %q", level.ID)
		} else {
			if err := level.Validate(l.Resolver, l.Registry); err == nil {

				data, err := Marshal(level)
				if err == nil {
					if err := os.MkdirAll(l.Dir, 0o755); err == nil {

						path := l.Path(level.ID)
						tmp, err := os.CreateTemp(l.Dir, "."+string(level.ID)+".*.tmp")
						if err == nil {

							tmp_name := tmp.Name()
							if _, err := tmp.Write(data); err == nil {
								if err := tmp.Close(); err == nil {
									if err := os.Rename(tmp_name, path); err == nil {
										return nil
									} else {

										os.Remove(tmp_name)
										return err

									}
								} else {

									os.Remove(tmp_name)
									return err

								}
							} else {

								tmp.Close()
								os.Remove(tmp_name)
								return err

							}

						} else {
							return err
						}

					} else {
						return err
					}
				} else {
					return err
				}

			} else {
				return err
			}
		}
	}

}

func (l *Library) Delete(id LevelID) error {

	if l == nil {
		return errors.New("nil level library")
	}
	if ValidLevelName(string(id)) == true {

		err := os.Remove(l.Path(id))
		if errors.Is(err, fs.ErrNotExist) == false {
			return err
		} else {
			return fmt.Errorf("levels.Library.Delete: Level %q has no editable file in %s", id, l.Dir)
		}

	} else {
		return fmt.Errorf("levels.Library.Delete: Invalid level id %q", id)
	}

}

// Rename rewrites a level under a new ID/file name, updating the id field and
// keeping the display name unless it matched the old file name.
func (l *Library) Rename(oldID, newID LevelID) error {

	if l == nil {
		return errors.New("nil level library")
	}
	if ValidLevelName(string(newID)) == false {
		return fmt.Errorf("levels.Library.Rename: Invalid level id %q", newID)
	} else if oldID == newID {
		return nil
	} else if _, err := os.Stat(l.Path(newID)); err == nil {
		return fmt.Errorf("levels.Library.Rename: Level %q already exists", newID)
	} else {

		level, _, err := l.Load(oldID)
		if err == nil {

			level.ID = newID
			if level.Name == string(oldID) {
				level.Name = string(newID)
			}
			if err := l.Save(level); err == nil {
				if err := os.Remove(l.Path(oldID)); err != nil && errors.Is(err, fs.ErrNotExist) == false {
					return err
				} else {
					return nil
				}
			} else {
				return err
			}

		} else {
			return err
		}

	}

}
