package levels

// ValidShowcaseKind reports whether kind identifies a showcase character.
func ValidShowcaseKind(kind string) bool {

	if kind == "vorticon" {
		return true
	} else {

		for _, k := range ShowcaseKinds() {

			if k == kind {
				return true
			}

		}
		return false

	}

}
