package hud

import "gokeen/engine/ui"
import "gokeen/game/session"
import "gokeen/levels"
import "fmt"

func DrawArenaHUD(b *ui.Batch, w, h float32, keen_score, alien_score int, winner session.Team, human *session.Actor, hud State) {

	if w <= 0 || h <= 0 {
		return
	}
	cx, cy := w*0.5, h*0.5

	// Crosshair: four ticks with a dynamic gap and a centre dot.
	gap := float32(6)
	tick := float32(9)
	cross_color := ui.RGBA(0.92, 0.97, 1.0, 0.92)
	if hud.HitMarkerTTL > 0 {

		gap = 10
		tick = 11
		cross_color = ui.RGBA(1.0, 0.72, 0.25, 1.0)

	}
	b.Rect(cx-gap-tick, cy-1, tick, 2, cross_color)
	b.Rect(cx+gap, cy-1, tick, 2, cross_color)
	b.Rect(cx-1, cy-gap-tick, 2, tick, cross_color)
	b.Rect(cx-1, cy+gap, 2, tick, cross_color)
	b.Rect(cx-2, cy-2, 4, 4, cross_color)

	// Team score strip at the top centre.
	score_w := float32(430)
	sx := cx - score_w*0.5
	panel(b, sx, 18, score_w, 52)
	left_label := hud.LeftLabel
	if left_label == "" {
		left_label = "KEENS"
	}
	right_label := hud.RightLabel
	if right_label == "" {
		right_label = "ALIENS"
	}
	score_text := fmt.Sprintf("%s  %d   :   %d  %s", left_label, keen_score, alien_score, right_label)
	b.TextCentered(cx, 18+(52-21)*0.5, 3, score_text, ui.ColorWhite)

	// Combat message / telegraph strip below the score.
	if hud.LastMessageTTL > 0 && hud.LastMessage != "" {

		color := ui.ColorGold
		if hud.ChargeAlertTTL > 0 && hud.LastMessage == "GARG CHARGING" {
			color = ui.ColorRed
		}
		msg_w := ui.TextWidth(hud.LastMessage, 2) + 28
		b.Rect(cx-msg_w*0.5, 82, msg_w, 34, ui.RGBA(0.02, 0.03, 0.05, 0.78))
		b.TextCentered(cx, 82+6, 2, hud.LastMessage, color)

	}

	// Health panel.
	hp := 0
	if human != nil {
		hp = human.Health
	}
	hp_color := ui.ColorWhite
	if hp <= 35 {
		hp_color = ui.ColorRed
	}
	panel_y := h - 112
	panel(b, 28, panel_y, 242, 74)
	b.Text(46, panel_y+12, 2, "HEALTH", ui.ColorDim)
	b.Text(46, panel_y+34, 3, fmt.Sprintf("%d", hp), hp_color)
	bar_x, bar_y, bar_w, bar_h := float32(130), panel_y+47, float32(118), float32(10)
	b.Rect(bar_x, bar_y, bar_w, bar_h, ui.RGBA(0.12, 0.14, 0.18, 0.95))
	if hp > 0 {

		fill := hp_color
		b.Rect(bar_x, bar_y, bar_w*float32(hp)/100, bar_h, fill)

	}
	b.Outline(bar_x, bar_y, bar_w, bar_h, 1, ui.RGB(0.30, 0.36, 0.42))

	// Ammo / reload panel.
	ammo_text := "0"
	reloading := false
	if human != nil {

		ammo_text = fmt.Sprintf("%d / INF", human.Magazine)
		if human.Ammo >= 0 {
			ammo_text = fmt.Sprintf("%d / %d", human.Magazine, human.Ammo)
		}
		reloading = human.Reloading

	}
	ammo_x := w - 286
	panel(b, ammo_x, panel_y, 258, 74)
	label := "PULSE RIFLE"
	if human != nil && human.PogoEnabled {
		if human.SpecialActive == true {
			label = "POGO  CTRL: GUN"
		} else {
			label = "GUN  CTRL: POGO"
		}
	}
	b.Text(ammo_x+18, panel_y+12, 2, label, ui.ColorDim)
	b.TextRight(w-46, panel_y+34, 3, ammo_text, ui.ColorWhite)
	if reloading && human != nil {

		frac := float32(1)
		if human.Weapon.ReloadTime > 0 {
			frac = 1 - human.ReloadTimer/human.Weapon.ReloadTime
		}
		if frac < 0 {
			frac = 0
		}
		if frac > 1 {
			frac = 1
		}
		rx, ry, rw, rh := ammo_x+18, panel_y+58, float32(222), float32(6)
		b.Rect(rx, ry, rw, rh, ui.RGBA(0.12, 0.14, 0.18, 0.95))
		b.Rect(rx, ry, rw*frac, rh, ui.ColorLine)

	}

	// Keycard inventory strip at the bottom centre.
	if human != nil {

		cards := levels.KeyCards()
		slot_w := float32(34)
		strip_w := float32(len(cards))*slot_w + 18
		strip_x := cx - strip_w*0.5
		strip_y := h - 72
		panel(b, strip_x, strip_y, strip_w, 54)
		for i, card := range cards {

			x := strip_x + 9 + float32(i)*slot_w
			y := strip_y + 8
			owned := human.Keys&session.KeyMask(card.ID) != 0
			col := keyCardColor(card.ID)
			if owned == true {

				b.Rect(x, y, 28, 38, col)
				b.Outline(x, y, 28, 38, 2, ui.ColorInk)
				b.TextFace(x+3, y+4, 1.5, card.Letter, ui.ColorInk, ui.FontGalactic)

			} else {

				b.Rect(x, y, 28, 38, ui.RGBA(0.08, 0.10, 0.14, 0.90))
				b.Outline(x, y, 28, 38, 1, ui.RGBA(0.26, 0.30, 0.36, 0.85))
				b.TextFace(x+3, y+4, 1.5, card.Letter, ui.RGBA(0.30, 0.34, 0.40, 0.95), ui.FontGalactic)

			}

		}

	}

	if winner != session.TeamNone {

		text := "KEENS WIN THE MATCH"
		color := ui.ColorGreen
		if winner == session.TeamAlien {

			text = "ALIENS WIN THE MATCH"
			color = ui.ColorRed

		}
		bw := ui.TextWidth(text, 3) + 50
		b.Rect(cx-bw*0.5, 126, bw, 48, ui.RGBA(0.02, 0.03, 0.05, 0.86))
		b.Outline(cx-bw*0.5, 126, bw, 48, 2, color)
		b.TextCentered(cx, 126+13, 3, text, color)

	}

	if human != nil && human.Alive && human.Effect.Kind == session.EffectFrozen {

		e := human.Effect
		msg := fmt.Sprintf("FROZEN  %.1fS", session.FreezeLock-e.Age)
		if e.Age >= session.FreezeLock {
			msg = fmt.Sprintf("TAP MOVE, JUMP OR FIRE   %d/%d   %.1fS", e.Cracks, session.BreakoutPresses, max(0, session.FreezeTimeout-e.Age))
		}
		width := ui.TextWidth(msg, 2) + 36
		panel(b, cx-width/2, cy+84, width, 44)
		b.TextCentered(cx, cy+98, 2, msg, ui.RGB(.62, .93, 1))

	}

	// Respawn overlay.
	if human != nil && human.Alive == false {

		title := "YOU WERE HIT"
		tint := ui.RGBA(0.04, 0.0, 0.0, 0.46)
		ink := ui.ColorRed
		switch human.Effect.Kind {

		case session.EffectFrozen:
			title, tint, ink = "FROZEN SOLID", ui.RGBA(.06, .36, .63, .24), ui.RGB(.62, .93, 1)

		case session.EffectBurn:
			title, tint = "BURNED", ui.RGBA(.94, .15, 0, .2)

		case session.EffectBite:
			title = "EATEN BY PAT PAT"

		}
		b.Rect(0, 0, w, h, tint)
		pw := float32(460)
		px := cx - pw*0.5
		py := cy - 62
		if human.Effect.Kind != 0 {
			py = h - 154
		}
		panel(b, px, py, pw, 124)
		b.TextCentered(cx, py+20, 3, title, ink)
		b.TextCentered(cx, py+70, 2, fmt.Sprintf("RESPAWNING IN %.1fS", maxf(human.RespawnTimer, 0)), ui.ColorWhite)

	}

}
