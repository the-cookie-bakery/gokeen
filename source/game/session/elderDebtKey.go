package session

// ActorID zero is the "no actor" sentinel elsewhere, while the first spawned
// actor legitimately has ID zero. Elder debt entries therefore store a key
// shifted by one; the public helpers always take and return real ActorIDs.
func elderDebtKey(target ActorID) ActorID { return target + 1 }
