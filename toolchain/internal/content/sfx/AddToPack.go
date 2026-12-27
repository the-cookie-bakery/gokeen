package sfx

import "fmt"
import "gokeen/assets"

func AddToPack(p *assets.Pack) error {

	if p != nil {

		for _, def := range Clips() {
			p.Audio[def.ID] = assets.AudioClip{
				ID: def.ID, Name: def.Name, Channels: 1, Rate: SampleRate, PCM: toPCM(def.Samples),
			}
		}
		return nil

	} else {
		return fmt.Errorf("sfx.AddToPack: Nil pack")
	}

}
