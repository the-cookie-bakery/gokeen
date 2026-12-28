package main

func heightsForKind(kind string) float32 {

	switch kind {

	case "pickup":
		return 1

	case "showcase_sign":
		return 3.17

	case "vorticon_elder":
		return 2.25

	case "keen":
		return 1.60

	case "yorp":
		return 2.00

	case "robot":
		return 2.2

	case "garg":
		return 2.90

	case "vorticon", "vorticon_guard", "vorticon_grunt", "vorticon_ninja", "vorticon_woman":
		return 2.40

	default:
		return 1.60

	}

}
