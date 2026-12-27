package assets

func ValidStyleID(id string) bool {

	if id != "" {

		for i, r := range id {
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
