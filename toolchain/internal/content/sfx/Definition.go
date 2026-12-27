package sfx

import "gokeen/assets"

type Definition struct {
	ID      assets.AudioClipID
	Name    string
	Group   string
	Samples []float32
}
