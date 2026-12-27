package vulkan

// ScreenFX carries gameplay-driven post effects: damage vignette, low-health
// desaturation, death fade, respawn flash, and the Garg impact shockwave.
type ScreenFX struct {
	Damage        float32
	LowHealth     float32
	Fade          float32
	Flash         float32
	ShockStrength float32
	ShockCenter   [2]float32
	ShockRadius   float32
}
