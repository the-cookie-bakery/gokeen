package levels

import "embed"

func EmbeddedLevelFiles() embed.FS {
	return embeddedLevels
}
