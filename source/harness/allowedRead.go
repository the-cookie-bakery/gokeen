package harness

func allowedRead(policy Policy, tool string) bool {

	for _, name := range policy.AllowReadTools {
		if name == tool {
			return true
		}
	}
	return false

}
