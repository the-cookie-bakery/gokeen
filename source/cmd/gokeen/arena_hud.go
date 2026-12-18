package main

import (
	"fmt"

	"gokeen/engine/ui"
	"gokeen/gameplay/session"
)

func drawArenaHUD(b *ui.Batch, w, h float32, keenScore, alienScore int, winner session.Team, human *session.Actor, hud arenaHudState) {
	if w <= 0 || h <= 0 {
		return
	}
	cx, cy := w*0.5, h*0.5

	// Crosshair: four ticks with a dynamic gap and a centre dot.
	gap := float32(6)
	tick := float32(9)
	crossColor := ui.RGBA(0.92, 0.97, 1.0, 0.92)
	if hud.hitMarkerTTL > 0 {
		gap = 10
		tick = 11
		crossColor = ui.RGBA(1.0, 0.72, 0.25, 1.0)
	}
	b.Rect(cx-gap-tick, cy-1, tick, 2, crossColor)
	b.Rect(cx+gap, cy-1, tick, 2, crossColor)
	b.Rect(cx-1, cy-gap-tick, 2, tick, crossColor)
	b.Rect(cx-1, cy+gap, 2, tick, crossColor)
	b.Rect(cx-2, cy-2, 4, 4, crossColor)

	// Team score strip at the top centre.
	scoreW := float32(430)
	sx := cx - scoreW*0.5
	drawPanel(b, sx, 18, scoreW, 52)
	scoreText := fmt.Sprintf("KEENS  %d   :   %d  ALIENS", keenScore, alienScore)
	b.TextCentered(cx, 18+(52-21)*0.5, 3, scoreText, ui.ColorWhite)

	// Combat message / telegraph strip below the score.
	if hud.lastMessageTTL > 0 && hud.lastMessage != "" {
		color := ui.ColorGold
		if hud.chargeAlertTTL > 0 && hud.lastMessage == "GARG CHARGING" {
			color = ui.ColorRed
		}
		msgW := ui.TextWidth(hud.lastMessage, 2) + 28
		b.Rect(cx-msgW*0.5, 82, msgW, 34, ui.RGBA(0.02, 0.03, 0.05, 0.78))
		b.TextCentered(cx, 82+6, 2, hud.lastMessage, color)
	}

	// Health panel.
	hp := 0
	if human != nil {
		hp = human.Health
	}
	hpColor := ui.ColorWhite
	if hp <= 35 {
		hpColor = ui.ColorRed
	}
	panelY := h - 112
	drawPanel(b, 28, panelY, 242, 74)
	b.Text(46, panelY+12, 2, "HEALTH", ui.ColorDim)
	b.Text(46, panelY+34, 3, fmt.Sprintf("%d", hp), hpColor)
	barX, barY, barW, barH := float32(130), panelY+47, float32(118), float32(10)
	b.Rect(barX, barY, barW, barH, ui.RGBA(0.12, 0.14, 0.18, 0.95))
	if hp > 0 {
		fill := hpColor
		b.Rect(barX, barY, barW*float32(hp)/100, barH, fill)
	}
	b.Outline(barX, barY, barW, barH, 1, ui.RGB(0.30, 0.36, 0.42))

	// Ammo / reload panel.
	ammoText := "0"
	reloading := false
	if human != nil {
		ammoText = fmt.Sprintf("%d / INF", human.Magazine)
		reloading = human.Reloading
	}
	ammoX := w - 286
	drawPanel(b, ammoX, panelY, 258, 74)
	b.Text(ammoX+18, panelY+12, 2, "PULSE RIFLE", ui.ColorDim)
	b.TextRight(w-46, panelY+34, 3, ammoText, ui.ColorWhite)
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
		rx, ry, rw, rh := ammoX+18, panelY+58, float32(222), float32(6)
		b.Rect(rx, ry, rw, rh, ui.RGBA(0.12, 0.14, 0.18, 0.95))
		b.Rect(rx, ry, rw*frac, rh, ui.ColorLine)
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

	// Respawn overlay.
	if human != nil && !human.Alive {
		b.Rect(0, 0, w, h, ui.RGBA(0.04, 0.0, 0.0, 0.46))
		pw := float32(460)
		px := cx - pw*0.5
		py := cy - 62
		drawPanel(b, px, py, pw, 124)
		b.TextCentered(cx, py+20, 3, "YOU WERE HIT", ui.ColorRed)
		b.TextCentered(cx, py+70, 2, fmt.Sprintf("RESPAWNING IN %.1fS", maxf(human.RespawnTimer, 0)), ui.ColorWhite)
	}
}

func maxf(v, min float32) float32 {
	if v < min {
		return min
	}
	return v
}

func pauseButtonRect(w, h float32, index int) uiRect {
	bw, bh := float32(300), float32(54)
	x := w*0.5 - bw*0.5
	y := h*0.5 - 16 + float32(index)*66
	return uiRect{X: x, Y: y, W: bw, H: bh}
}

func drawPauseOverlay(b *ui.Batch, w, h float32, selected int, mouseX, mouseY float32, subtitle string) {
	b.Rect(0, 0, w, h, ui.RGBA(0.01, 0.02, 0.035, 0.62))
	pw, ph := float32(430), float32(300)
	px, py := w*0.5-pw*0.5, h*0.5-ph*0.5
	drawPanel(b, px, py, pw, ph)
	b.TextCentered(w*0.5, py+26, 5, "PAUSED", ui.ColorWhite)
	b.TextCentered(w*0.5, py+78, 1.6, subtitle, ui.ColorDim)
	labels := []string{"RESUME", "LEAVE TO MENU"}
	for i, label := range labels {
		r := pauseButtonRect(w, h, i)
		hovered := i == selected || r.contains(mouseX, mouseY)
		drawButton(b, r, label, hovered, 2.5)
	}
}

// drawMenuBackdrop fills the screen with a dark space/sci-fi gradient-like
// composition built from simple rectangles and a subtle perspective grid.
func drawMenuBackdrop(b *ui.Batch, w, h float32) {
	b.Rect(0, 0, w, h, ui.RGB(0.025, 0.035, 0.06))
	// Horizontal bands.
	for i := 0; i < 12; i++ {
		t := float32(i) / 11
		c := ui.RGB(0.03+0.035*t, 0.045+0.045*t, 0.075+0.075*t)
		b.Rect(0, h*0.55*t, w, h*0.55/11+1, c)
	}
	// Floor grid in the lower part of the screen.
	horizon := h * 0.60
	for i := 0; i < 11; i++ {
		y := horizon + (h-horizon)*float32(i)/10
		b.Rect(0, y, w, 1, ui.RGBA(0.20, 0.42, 0.48, 0.28))
	}
	for i := -10; i <= 10; i++ {
		xTop := w*0.5 + float32(i)*w*0.03
		xBottom := w*0.5 + float32(i)*w*0.12
		b.Line(xTop, horizon, xBottom, h, 1, ui.RGBA(0.20, 0.42, 0.48, 0.20))
	}
}
