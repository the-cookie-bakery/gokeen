package session

type ActorKind uint8

func (k ActorKind) String() string {
	switch k {

	case KindKeen:
		return "keen"

	case KindYorp:
		return "yorp"

	case KindGarg:
		return "garg"

	case KindVorticon:
		return "vorticon"

	default:
		return "unknown"

	}
}
