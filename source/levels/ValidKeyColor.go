package levels

// ValidKeyColor reports whether a key/door identifier is a supported keycard
// letter or color alias.
func ValidKeyColor(key string) bool {

	_, ok := KeyCardByID(lowerASCII(key))
	if ok == true {

		return true
	} else {
		return false
	}

}
