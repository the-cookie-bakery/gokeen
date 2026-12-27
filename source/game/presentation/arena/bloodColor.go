package arena

import "gokeen/game/session"

func bloodColor(kind session.ActorKind) [4]float32 {
	switch kind {

	case session.KindYorp:
		return [4]float32{0.95, 0.80, 0.07, 0.95} // acidic yellow ichor

	case session.KindGarg:
		return [4]float32{0.62, 0.035, 0.025, 0.95} // deep red blood

	default:
		return [4]float32{0.76, 0.065, 0.045, 0.95}

	}
}
