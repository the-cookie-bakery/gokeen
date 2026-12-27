package levels

// ValidLevelName enforces the file/level ID rule: lowercase letters, digits,
// underscore, and hyphen, starting with a letter or digit.
func ValidLevelName(name string) bool {

	if (name == "" || len(name) > 48) == false {

		for i, r := range name {
			switch {

			case r >= 'a' && r <= 'z':

			case r >= '0' && r <= '9':

			case r == '_' || r == '-':
				if i == 0 {
					return false
				}

			default:
				return false

			}
		}
		return true

	} else {
		return false
	}

}
