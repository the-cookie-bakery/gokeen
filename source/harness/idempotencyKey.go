package harness

func idempotencyKey(principal PrincipalID, key string) string {
	return string(principal) + "\x00" + key
}
