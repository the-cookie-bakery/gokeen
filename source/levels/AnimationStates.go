package levels

// Canonical animation state names shared by runtime visuals, asset linting,
// and showcase validation. Never use the retired aliases in game code.
const (
	StateIdle   = "idle"
	StateWalk   = "walk"
	StateRun    = "run"
	StateJump   = "jump"
	StateLand   = "land"
	StateThink  = "think"
	StateAlert  = "alert"
	StateAim    = "aim"
	StateAttack = "attack"
	StateHurt   = "hurt"
	StateConk   = "conk"
	StateDie    = "die"
	StateDead   = "dead"
)

// AssetAnimationStates returns the canonical animation states authored for an
// asset kind. Runtime visuals load clips from this list; showcase states use
// the same canonical vocabulary.
func AssetAnimationStates(kind string) []string {
	switch kind {

	case "keen":
		return []string{StateIdle, StateWalk, StateRun, StateJump, StateLand, StateAttack, StateHurt, StateDie}

	case "yorp":
		return []string{StateIdle, StateWalk, StateRun, StateThink, StateAlert, StateAttack, StateHurt, StateConk, StateDie}

	case "robot":
		return []string{StateIdle, StateWalk, StateRun, StateThink, StateAlert, StateAim, StateAttack, StateHurt, StateDie, StateDead}

	case "garg":
		return []string{StateIdle, StateWalk, StateRun, StateThink, StateAlert, StateAttack, StateHurt, StateDie, StateDead}

	case "vorticon_guard", "vorticon_ninja":
		return []string{StateIdle, StateWalk, StateRun, StateJump, StateLand, StateAttack, StateHurt, StateDie}
	case "vorticon", "vorticon_grunt":
		return []string{StateIdle, StateWalk, StateRun, StateJump, StateLand, StateAim, StateAttack, StateHurt, StateDie}
	case "vorticon_woman":
		return []string{StateIdle, StateWalk, StateRun, StateJump, StateLand, StateAttack, StateHurt, StateDie}

	default:
		return nil

	}
}

// IsRetiredAnimationState reports whether a clip state name is a legacy alias
// that must not be referenced by game code or authored assets.
func IsRetiredAnimationState(name string) bool {
	switch name {
	case "roll", "shoot", "fire", "bite", "slash", "scan", "think2", "lunge", "spit":
		return true
	default:
		return false
	}
}
