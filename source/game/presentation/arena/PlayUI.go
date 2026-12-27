package arena

import "gokeen/engine/audio"

func PlayUI(m *audio.Mixer, id string, volume float32) {

	if m == nil {
		return
	}
	m.PlayUI(audioClip(id), volume)

}
