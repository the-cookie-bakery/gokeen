package blenderasset

// RequiredCommonClips are the canonical animation state names required on
// rigged character and enemy assets. Specialized states may be added, but
// standard locomotion and combat actions must use these names.
var RequiredCommonClips = []string{"idle", "walk", "run", "attack", "hurt", "die"}

// RetiredClipAliases maps legacy action names to the canonical state that
// replaces them. Import and lint reject these names so runtime callers can
// rely on the common vocabulary.
var RetiredClipAliases = map[string]string{
	"roll":   "run",
	"shoot":  "attack",
	"fire":   "attack",
	"bite":   "attack",
	"slash":  "attack",
	"think2": "think",
	"scan":   "think",
	"lunge":  "attack",
	"spit":   "attack",
}

// RequiresCommonClips reports whether a lint profile is an animated
// character/enemy contract.
func RequiresCommonClips(profile string) bool {
	return profile == "character" || profile == "enemy"
}
