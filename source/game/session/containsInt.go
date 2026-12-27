package session

func containsInt(s []int, v int) bool {

	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false

}
