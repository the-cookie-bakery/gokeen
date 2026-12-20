package levels

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Library resolves levels from a filesystem directory with embedded fallback.
// The project keeps editable levels in source/levels/data; standalone builds
// still fall back to the copies compiled into the binary.
type Library struct {
	Dir      string
	Resolver AssetResolver
	Registry *Registry
}

type Summary struct {
	ID       LevelID
	Name     string
	Style    string
	Path     string
	Embedded bool
	Error    string
}

// DefaultDir picks the editable project level directory. GOKEEN_LEVELS_DIR
// overrides the search, so tests and custom builds can point anywhere.
func DefaultDir() string {
	if v := strings.TrimSpace(os.Getenv("GOKEEN_LEVELS_DIR")); v != "" {
		return v
	}
	for _, candidate := range []string{"levels/data", filepath.Join("source", "levels", "data")} {
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate
		}
	}
	return filepath.Join("levels", "data")
}

func NewLibrary(dir string, resolver AssetResolver) *Library {
	if dir == "" {
		dir = DefaultDir()
	}
	return &Library{Dir: dir, Resolver: resolver, Registry: BuiltinRegistry()}
}

// ValidLevelName enforces the file/level ID rule: lowercase letters, digits,
// underscore, and hyphen, starting with a letter or digit.
func ValidLevelName(name string) bool {
	if name == "" || len(name) > 48 {
		return false
	}
	for i, r := range name {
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
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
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
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	if entries, err := fs.ReadDir(EmbeddedLevelFiles(), "data"); err == nil {
		for _, entry := range entries {
			id := strings.TrimSuffix(entry.Name(), ".json")
			if strings.HasSuffix(entry.Name(), ".json") && !seen[id] {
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
	if !ValidLevelName(string(id)) {
		return nil, nil, fmt.Errorf("invalid level id %q", id)
	}
	path := l.Path(id)
	data, err := os.ReadFile(path)
	if err == nil {
		lvl, lerr := Load(data, l.Resolver, l.Registry)
		if lerr != nil {
			return nil, nil, lerr
		}
		if lvl.ID != id {
			return nil, nil, fmt.Errorf("level file %s declares id %q", path, lvl.ID)
		}
		return lvl, data, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return nil, nil, err
	}
	data, err = EmbeddedLevelData(id)
	if err != nil {
		return nil, nil, err
	}
	lvl, lerr := Load(data, l.Resolver, l.Registry)
	if lerr != nil {
		return nil, nil, lerr
	}
	return lvl, data, nil
}

// LoadBytes validates an in-memory level document (e.g. received from a LAN
// host) using the shared resolver and registry.
func (l *Library) LoadBytes(data []byte) (*Level, error) {
	if l == nil {
		return nil, errors.New("nil level library")
	}
	return Load(data, l.Resolver, l.Registry)
}

func Marshal(level *Level) ([]byte, error) {
	if level == nil {
		return nil, errors.New("nil level")
	}
	data, err := json.MarshalIndent(level, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// Save validates and atomically writes the level to <Dir>/<id>.json.
func (l *Library) Save(level *Level) error {
	if l == nil || level == nil {
		return errors.New("nil library or level")
	}
	if !ValidLevelName(string(level.ID)) {
		return fmt.Errorf("invalid level id %q", level.ID)
	}
	if err := level.Validate(l.Resolver, l.Registry); err != nil {
		return err
	}
	data, err := Marshal(level)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(l.Dir, 0o755); err != nil {
		return err
	}
	path := l.Path(level.ID)
	tmp, err := os.CreateTemp(l.Dir, "."+string(level.ID)+".*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, path); err != nil {
		os.Remove(tmpName)
		return err
	}
	return nil
}

func (l *Library) Delete(id LevelID) error {
	if l == nil {
		return errors.New("nil level library")
	}
	if !ValidLevelName(string(id)) {
		return fmt.Errorf("invalid level id %q", id)
	}
	err := os.Remove(l.Path(id))
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("level %q has no editable file in %s", id, l.Dir)
	}
	return err
}

// Rename rewrites a level under a new ID/file name, updating the id field and
// keeping the display name unless it matched the old file name.
func (l *Library) Rename(oldID, newID LevelID) error {
	if l == nil {
		return errors.New("nil level library")
	}
	if !ValidLevelName(string(newID)) {
		return fmt.Errorf("invalid level id %q", newID)
	}
	if oldID == newID {
		return nil
	}
	if _, err := os.Stat(l.Path(newID)); err == nil {
		return fmt.Errorf("level %q already exists", newID)
	}
	level, _, err := l.Load(oldID)
	if err != nil {
		return err
	}
	level.ID = newID
	if level.Name == string(oldID) {
		level.Name = string(newID)
	}
	if err := l.Save(level); err != nil {
		return err
	}
	if err := os.Remove(l.Path(oldID)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
