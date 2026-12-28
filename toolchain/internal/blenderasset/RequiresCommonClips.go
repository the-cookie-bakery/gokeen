package blenderasset

// RequiresCommonClips reports whether a lint profile is an animated
// character/enemy contract.
func RequiresCommonClips(profile string) bool {
	return profile == "character" || profile == "enemy"
}
