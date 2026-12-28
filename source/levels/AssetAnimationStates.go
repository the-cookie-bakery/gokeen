package levels

// AssetAnimationStates returns the canonical animation states authored for an
// asset kind. Runtime visuals load clips from this list; showcase states use
// the same canonical vocabulary.
func AssetAnimationStates(kind string) []string {
	switch kind {

	case "keen":
		return []string{StateIdle, StateWalk, StateRun, StateJump, StateLand, StateThink, StateAlert, StateAim, StateAttack, StateHurt, StateDie, StateDead, StateSpecial, StateSpecialJump, StateSpecialLand,
			StateDodgeForward, StateDodgeBackward, StateDodgeLeft, StateDodgeRight}

	case "yorp":
		return []string{StateIdle, StateWalk, StateRun, StateJump, StateLand, StateThink, StateAlert, StateAttack, StateHurt, StateDie, StateDead}

	case "robot":
		return []string{StateIdle, StateWalk, StateRun, StateThink, StateAlert, StateAim, StateAttack, StateHurt, StateDie, StateDead}

	case "garg":
		return []string{StateIdle, StateWalk, StateRun, StateJump, StateLand, StateThink, StateAlert, StateAim, StateAttack, StateHurt, StateDie, StateDead}

	case "vorticon", "vorticon_guard", "vorticon_grunt", "vorticon_ninja", "vorticon_woman":
		return []string{StateIdle, StateWalk, StateRun, StateJump, StateLand, StateThink, StateAlert, StateAim, StateAttack, StateHurt, StateDie, StateDead}

	case "vorticon_elder":
		return []string{StateIdle, StateWalk, StateRun, StateJump, StateLand, StateThink, StateAlert, StateAim, StateAttack, StateHurt, StateDie, StateDead}

	default:
		return nil

	}
}
