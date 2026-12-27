package levels

// KeyCardID returns the canonical card letter for a key/door value.
func KeyCardID(key string) (string, bool) {

	card, ok := KeyCardByID(lowerASCII(key))
	if ok == true {

		return card.ID, true
	} else {
		return "", false
	}

}
