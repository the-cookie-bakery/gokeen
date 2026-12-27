package blenderasset

func contains(list []string, want string) bool {

	for _, v := range list {
		if v == want {
			return true
		}
	}
	return false

}
