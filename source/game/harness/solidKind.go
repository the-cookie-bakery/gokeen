package gameharness

func solidKind(kind string) bool {

	switch kind {

	case "floor", "wall", "high", "cover", "tunnel", "ramp", "platform":
		return true
	}
	return false

}
