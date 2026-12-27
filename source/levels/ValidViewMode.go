package levels

// ValidViewMode reports whether mode is a supported camera perspective.
func ValidViewMode(mode ViewMode) bool {
	return mode == ViewFirstPerson || mode == ViewThirdPerson
}
