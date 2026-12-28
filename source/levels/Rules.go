package levels

import "bytes"
import "encoding/json"
import "fmt"

// Rules contains the per-level gameplay switches that the simulation must
// honour. Custom unmarshalling rejects missing required keys instead of silently
// treating them as false or guessing a runtime.
type Rules struct {
	AmmoMode          string     `json:"ammo_mode,omitempty"`
	PatrolDistance    int        `json:"patrol_distance,omitempty"`
	Encounter         *Encounter `json:"encounter,omitempty"`
	PogoAllowed       bool       `json:"pogo_allowed"`
	Runtime           string     `json:"runtime"`
	FriendlyFire      *bool      `json:"friendly_fire,omitempty"`
	SpawnProtection   *float32   `json:"spawn_protection,omitempty"`
	SharedCheckpoints *bool      `json:"shared_checkpoints,omitempty"`
}

// FriendlyFireEnabled reports the explicit friendly-fire rule.
func (r Rules) FriendlyFireEnabled() bool {
	return r.FriendlyFire != nil && *r.FriendlyFire == true
}

// SpawnProtectionDuration returns the configured respawn protection or fallback.
func (r Rules) SpawnProtectionDuration(fallback float32) float32 {

	if r.SpawnProtection == nil {
		return fallback
	} else if *r.SpawnProtection < 0 {
		return 0
	} else {
		return *r.SpawnProtection
	}

}

// SharedCheckpointsEnabled reports the explicit shared-checkpoint rule.
func (r Rules) SharedCheckpointsEnabled() bool {
	return r.SharedCheckpoints != nil && *r.SharedCheckpoints == true
}

func (r *Rules) UnmarshalJSON(data []byte) error {

	var raw struct {
		AmmoMode          string     `json:"ammo_mode"`
		PatrolDistance    int        `json:"patrol_distance"`
		Encounter         *Encounter `json:"encounter"`
		PogoAllowed       *bool      `json:"pogo_allowed"`
		Runtime           *string    `json:"runtime"`
		FriendlyFire      *bool      `json:"friendly_fire"`
		SpawnProtection   *float32   `json:"spawn_protection"`
		SharedCheckpoints *bool      `json:"shared_checkpoints"`
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&raw); err == nil {
		if raw.PogoAllowed == nil {
			return fmt.Errorf("levels.Rules.UnmarshalJSON: rules.pogo_allowed is required")
		} else {
			if raw.Runtime == nil || *raw.Runtime == "" {
				return fmt.Errorf("levels.Rules.UnmarshalJSON: Rules.runtime is required")
			} else {

				r.PogoAllowed = *raw.PogoAllowed
				r.AmmoMode = raw.AmmoMode
				r.PatrolDistance = raw.PatrolDistance
				r.Encounter = raw.Encounter
				r.Runtime = *raw.Runtime
				r.FriendlyFire = raw.FriendlyFire
				r.SpawnProtection = raw.SpawnProtection
				r.SharedCheckpoints = raw.SharedCheckpoints
				return nil

			}
		}
	} else {
		return err
	}

}
