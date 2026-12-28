package levels

// Canonical animation state names shared by runtime visuals, asset linting,
// and showcase validation. Never use the retired aliases in game code.
const (
	StateIdle        = "idle"
	StateWalk        = "walk"
	StateRun         = "run"
	StateJump        = "jump"
	StateLand        = "land"
	StateSpecial     = "special"
	StateSpecialJump = "special_jump"
	StateSpecialLand = "special_land"
	StateThink       = "think"
	StateSit         = "sit"
	StateStand       = "stand"
	StateAlert       = "alert"
	StateAim         = "aim"
	StateAttack      = "attack"
	StateHurt        = "hurt"
	StateConk        = "conk"
	StateDie         = "die"
	StateDead        = "dead"
)
