package hud

import maths "gokeen/engine/mathematics"

// State holds HUD and post-processing feedback timers shared by the arena
// presentation.
type State struct {
	LeftLabel      string
	RightLabel     string
	ViewYaw        float32
	ViewPitch      float32
	LastMessage    string
	LastMessageTTL float32
	HitMarkerTTL   float32
	RecoilTTL      float32
	ChargeAlertTTL float32

	// Post-processing screen feedback timers.
	DamageTTL     float32
	ShockTTL      float32
	ShockDuration float32
	ShockStrength float32
	ShockRadius   float32
	ShockCenter   maths.Vec3
	Flash         float32
	Fade          float32
}
