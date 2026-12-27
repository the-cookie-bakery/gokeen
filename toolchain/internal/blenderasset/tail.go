package blenderasset

func tail(s string, n int) string {

	if len(s) > n {
		return s[len(s)-n:]
	} else {
		return s
	}

}
