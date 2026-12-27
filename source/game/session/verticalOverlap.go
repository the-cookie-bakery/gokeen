package session

func verticalOverlap(a, b *Actor) bool {

	pa, pb := profiles[a.Kind], profiles[b.Kind]
	return a.Position.Y < b.Position.Y+pb.Height && b.Position.Y < a.Position.Y+pa.Height

}
