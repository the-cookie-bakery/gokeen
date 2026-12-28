package levels

import "testing"

func TestAssetAnimationStatesUseCanonicalNames(t *testing.T) {

	required := []string{StateIdle, StateWalk, StateRun, StateAttack, StateHurt, StateDie}
	for _, kind := range ShowcaseKinds() {

		states := AssetAnimationStates(kind)
		if len(states) == 0 {
			t.Fatalf("%s: no animation states", kind)
		}
		seen := map[string]bool{}
		for _, state := range states {

			if IsRetiredAnimationState(state) == true {
				t.Fatalf("%s uses retired animation state %q", kind, state)
			}
			if seen[state] == true {
				t.Fatalf("%s declares duplicate state %q", kind, state)
			}
			seen[state] = true

		}
		for _, state := range required {
			if seen[state] == false {
				t.Fatalf("%s missing required common state %q", kind, state)
			}
		}
		if seen[StateJump] != seen[StateLand] {
			t.Fatalf("%s must declare jump and land together", kind)
		}

	}

}
