package assets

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
	"font":        true,
}
