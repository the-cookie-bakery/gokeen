package levels

import "embed"

//go:embed data/*.json
var embeddedLevels embed.FS
