package arena

import gamehud "gokeen/game/presentation/hud"
import gameui "gokeen/game/presentation/ui"

func pauseButtonRect(w, h float32, index int) gameui.Rect {

	r := gamehud.PauseButtonRect(w, h, index)
	return gameui.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H}

}
