package hud

import (
	"fmt"

	maths "gokeen/engine/mathematics"
	"gokeen/engine/ui"
	"gokeen/game/session"
)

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

func DrawArenaHUD(b *ui.Batch, w, h float32, keenScore, alienScore int, winner session.Team, human *session.Actor, hud State) {
	if w <= 0 || h <= 0 {
		return
	}
	cx, cy := w*0.5, h*0.5

	// Crosshair: four ticks with a dynamic gap and a centre dot.
	gap := float32(6)
	tick := float32(9)
	crossColor := ui.RGBA(0.92, 0.97, 1.0, 0.92)
	if hud.HitMarkerTTL > 0 {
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
	panel(b, sx, 18, scoreW, 52)
	left_label := hud.LeftLabel
	if left_label == "" {
		left_label = "KEENS"
	}
	right_label := hud.RightLabel
	if right_label == "" {
		right_label = "ALIENS"
	}
	scoreText := fmt.Sprintf("%s  %d   :   %d  %s", left_label, keenScore, alienScore, right_label)
	b.TextCentered(cx, 18+(52-21)*0.5, 3, scoreText, ui.ColorWhite)

	// Combat message / telegraph strip below the score.
	if hud.LastMessageTTL > 0 && hud.LastMessage != "" {
		color := ui.ColorGold
		if hud.ChargeAlertTTL > 0 && hud.LastMessage == "GARG CHARGING" {
			color = ui.ColorRed
		}
		msgW := ui.TextWidth(hud.LastMessage, 2) + 28
		b.Rect(cx-msgW*0.5, 82, msgW, 34, ui.RGBA(0.02, 0.03, 0.05, 0.78))
		b.TextCentered(cx, 82+6, 2, hud.LastMessage, color)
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
	panel(b, 28, panelY, 242, 74)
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
	panel(b, ammoX, panelY, 258, 74)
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
		panel(b, px, py, pw, 124)
		b.TextCentered(cx, py+20, 3, "YOU WERE HIT", ui.ColorRed)
		b.TextCentered(cx, py+70, 2, fmt.Sprintf("RESPAWNING IN %.1fS", maxf(human.RespawnTimer, 0)), ui.ColorWhite)
	}
}

func maxf(v, minimum float32) float32 {
	if v < minimum {

		return minimum
	}

	return v
}

func PauseButtonRect(w, h float32, index int) Rect {
	bw, bh := float32(300), float32(54)
	x := w*0.5 - bw*0.5
	y := h*0.5 - 16 + float32(index)*66
	return Rect{X: x, Y: y, W: bw, H: bh}
}

func DrawPauseOverlay(b *ui.Batch, w, h float32, selected int, mouseX, mouseY float32, subtitle string) {
	b.Rect(0, 0, w, h, ui.RGBA(0.01, 0.02, 0.035, 0.62))
	pw, ph := float32(430), float32(300)
	px, py := w*0.5-pw*0.5, h*0.5-ph*0.5
	panel(b, px, py, pw, ph)
	b.TextCentered(w*0.5, py+26, 5, "PAUSED", ui.ColorWhite)
	b.TextCentered(w*0.5, py+78, 1.6, subtitle, ui.ColorDim)
	labels := []string{"RESUME", "LEAVE TO MENU"}
	for i, label := range labels {
		r := PauseButtonRect(w, h, i)
		hovered := i == selected || r.Contains(mouseX, mouseY)
		button(b, r, label, hovered, 2.5)
	}
}

// drawMenuBackdrop fills the screen with a dark space/sci-fi gradient-like
// composition built from simple rectangles and a subtle perspective grid.
func DrawMenuBackdrop(b *ui.Batch, w, h float32) {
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

// Rect is a pixel-space HUD rectangle.
type Rect struct {
	X, Y, W, H float32
}

// Contains reports whether a point lies inside the rectangle.
func (r Rect) Contains(x, y float32) bool {
	return x >= r.X && x <= r.X+r.W && y >= r.Y && y <= r.Y+r.H
}

// panel draws a standard HUD panel background.
func panel(b *ui.Batch, x, y, w, h float32) {
	b.Rect(x, y, w, h, ui.ColorPanel)
	b.Outline(x, y, w, h, 2, ui.RGB(0.22, 0.34, 0.42))
}

// button draws a standard HUD button.
func button(b *ui.Batch, r Rect, label string, hovered bool, scale float32) {
	fill := ui.RGBA(0.10, 0.14, 0.20, 0.95)
	border := ui.RGB(0.32, 0.38, 0.46)
	text := ui.ColorWhite
	if hovered == true {

		fill = ui.RGBA(0.16, 0.36, 0.40, 0.98)
		border = ui.ColorLine
		text = ui.ColorGold
	}

	b.Rect(r.X, r.Y, r.W, r.H, fill)
	b.Outline(r.X, r.Y, r.W, r.H, 2, border)
	tw := ui.TextWidth(label, scale)
	b.Text(r.X+(r.W-tw)*0.5, r.Y+(r.H-7*scale)*0.5, scale, label, text)
}
