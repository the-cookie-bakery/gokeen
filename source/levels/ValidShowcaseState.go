package levels

// ValidShowcaseState reports whether state is selectable for kind. An empty
// state selects the kind's default idle state.
func ValidShowcaseState(kind, state string) bool {

	if state == "" {

		return ValidShowcaseKind(kind)

	} else {

		for _, s := range ShowcaseStates(kind) {

			if s == state {
				return true
			}

		}
		return false

	}

}
