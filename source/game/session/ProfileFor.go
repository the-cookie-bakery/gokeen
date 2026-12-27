package session

func ProfileFor(kind ActorKind) (Profile, bool) {

	p, ok := profiles[kind]
	return p, ok

}
