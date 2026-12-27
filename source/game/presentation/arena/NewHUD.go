package arena

import gamehud "gokeen/game/presentation/hud"
import "gokeen/levels"

// NewHUD creates arena HUD state initialized for a level.
func NewHUD(level *levels.Level) gamehud.State {

	left, right := ScoreLabels(level.EffectiveMode())
	angles := SpawnAnglesFor(level)
	return gamehud.State{LeftLabel: left, RightLabel: right, ViewYaw: angles.Yaw}

}
