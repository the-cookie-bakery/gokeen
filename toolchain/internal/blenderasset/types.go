// Package blenderasset extracts, lints, and compiles Blender-authored assets
// directly into runtime asset pack records. The .blend file is the sole
// editable source; no glTF or loose texture files are generated.
package blenderasset

import "regexp"

const ManifestTextName = "gokeen.asset.json"

const ManifestFormatVersion = 1

var namePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

var flexNamePattern = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*$`)

var stylePattern = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)

var validCategories = map[string]bool{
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

var validProfiles = map[string]bool{
	"enemy":     true,
	"character": true,
	"item":      true,
	"prop":      true,
	"block":     true,
}
