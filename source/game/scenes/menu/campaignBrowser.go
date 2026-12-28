package menu

import "gokeen/engine/ui"
import "gokeen/game/campaign"
import gameui "gokeen/game/presentation/ui"
import "gokeen/levels"
import "bytes"
import _ "embed"
import "fmt"
import "image/png"
import "slices"
import "strings"

//go:embed keen1.png
var canyonPreview []byte

const (
	catalogPage = iota
	detailsPage
	selectPage
	confirmPage
	resultsPage
)

type campaignBrowser struct {
	page     int
	selected int
	def      campaign.Definition
	names    map[string]string
	state    *campaign.State
	message  string
	preview  ui.Batch
}

func (c *campaignBrowser) open(g Host) {

	*c = campaignBrowser{state: campaign.LoadState(), names: make(map[string]string)}
	c.buildPreview()
	if g.Library() != nil {

		list, err := g.Library().List()
		if err != nil {
			c.message = err.Error()
		}
		for _, info := range list {
			if info.Error == "" {
				c.names[string(info.ID)] = strings.ToUpper(info.Name)
			}
		}

	}

}

// Cache the low-resolution canyon as horizontal palette runs. The menu's
// solid-colour batch is shared with the font atlas and uses linear RGB.
func (c *campaignBrowser) buildPreview() {

	img, err := png.Decode(bytes.NewReader(canyonPreview))
	if err == nil {
		for y := 0; y < img.Bounds().Dy(); y++ {
			for x := 0; x < img.Bounds().Dx(); {

				pixel := img.At(x, y)
				end := x + 1
				for end < img.Bounds().Dx() && img.At(end, y) == pixel {
					end++
				}
				r, g, b, _ := pixel.RGBA()
				channel := func(v uint32) float32 {

					value := float32(v) / 65535
					return value * value

				}
				c.preview.Rect(float32(x*4), float32(y*4), float32((end-x)*4), 4, ui.RGB(channel(r), channel(g), channel(b)))
				x = end

			}
		}
	}

}

func (c *campaignBrowser) show(page int) {

	c.page, c.selected = page, 0
	c.message = ""

}

func (c *campaignBrowser) rows() (string, []string) {

	p := c.state.Snapshot()
	title := strings.ToUpper(c.def.Name)
	var labels []string
	switch c.page {

	case catalogPage:
		title = "CAMPAIGNS"
		for _, d := range campaign.Catalog {
			labels = append(labels, strings.ToUpper(d.Name))
		}

	case detailsPage:
		if p.CampaignID == c.def.ID && p.Lives > 0 && slices.Contains(c.def.Levels, p.LevelID) {
			labels = append(labels, "CONTINUE")
		}
		labels = append(labels, "NEW GAME", "LEVEL SELECT")

	case selectPage:
		title = "LEVEL SELECT"
		for i, id := range c.def.Levels {

			name := c.names[id]
			if c.unlocked(i) == false {
				name = "LOCKED"
			}
			labels = append(labels, fmt.Sprintf("%02d   %s", i+1, name))

		}

	case confirmPage:
		title = "REPLACE SAVED GAME?"
		labels = append(labels, "CANCEL", "START NEW GAME")

	case resultsPage:
		if p.Lives <= 0 {
			return "GAME OVER", []string{"MAIN MENU"}
		} else if p.CampaignComplete == true {
			return "CAMPAIGN COMPLETE!", []string{"MAIN MENU"}
		} else {
			return "LEVEL COMPLETE!", []string{"CONTINUE", "SAVE AND QUIT"}
		}

	}
	return title, append(labels, "BACK")

}

func (c *campaignBrowser) unlocked(i int) bool {

	p := c.state.Snapshot()
	return i == 0 || p.CampaignID == c.def.ID && (c.def.Levels[i] == p.LevelID || slices.Contains(p.CompletedLevels, c.def.Levels[i]))

}

func (c *campaignBrowser) rect(w, h float32, i, count int) gameui.Rect {

	step := min(float32(60), float32(455)/float32(count))
	return gameui.Rect{X: w/2 - 312, Y: h/2 - 125 + float32(i)*step, W: 624, H: step - 5}

}

func (c *campaignBrowser) draw(b *ui.Batch, w, h float32) {

	title, rows := c.rows()
	p := c.state.Snapshot()
	gameui.DrawPanel(b, w/2-365, h/2-340, 730, 680)
	gameui.DrawHeading(b, w/2, h/2-309, 3.3, title)
	subtitle := "SELECT A CAMPAIGN"
	if c.page != catalogPage {

		completed := 0
		if p.CampaignID == c.def.ID {
			completed = len(p.CompletedLevels)
		}
		subtitle = fmt.Sprintf("%d / %d LEVELS   -   %d LIVES   -   SCORE %d", completed, len(c.def.Levels), p.Lives, p.Score)
		if p.CampaignID == c.def.ID && p.LevelID != "" && p.Lives > 0 {
			b.TextCentered(w/2, h/2-205, 2, c.names[p.LevelID], gameui.Gold)
		}
		for i := range c.def.Levels {

			color := gameui.Edge
			if i < completed {
				color = gameui.Gold
			}
			step := float32(570) / float32(len(c.def.Levels))
			b.Rect(w/2-285+float32(i)*step, h/2-162, step-4, 9, color)

		}

	}
	b.TextCentered(w/2, h/2-247, 2, subtitle, gameui.Hint)
	for i, row := range rows {
		gameui.DrawButton(b, c.rect(w, h, i, len(rows)), row, c.selected == i, 2.4)
	}
	if c.message != "" {
		b.TextCentered(w/2, h/2+310, 1.7, b.FitLine(c.message, 1.7, 670, false), gameui.Warning)
	} else if c.page == catalogPage {

		index := min(c.selected, len(campaign.Catalog)-1)
		d := campaign.Catalog[index]
		count := 0
		if p.CampaignID == d.ID {
			count = len(p.CompletedLevels)
		}
		b.TextCentered(w/2, h/2+22, 2, fmt.Sprintf("%d / %d LEVELS   -   SINGLE PLAYER", count, len(d.Levels)), gameui.Gold)
		if d.ID == "keen1" {

			start := len(b.Vertices)
			b.Vertices = append(b.Vertices, c.preview.Vertices...)
			for i := start; i < len(b.Vertices); i++ {

				b.Vertices[i].Pos[0] += w/2 - 296
				b.Vertices[i].Pos[1] += h/2 + 68

			}

		}

	}

}

func (c *campaignBrowser) input(st *menuState, in gameui.Input, w, h float32) menuAction {

	_, rows := c.rows()
	if in.Pressed(gameui.KeyDown) == true {
		c.selected = (c.selected + 1) % len(rows)
	}
	if in.Pressed(gameui.KeyUp) == true {
		c.selected = (c.selected + len(rows) - 1) % len(rows)
	}
	activate := in.Pressed(gameui.KeyEnter) || in.Pressed(int(' '))
	for i := range rows {

		r := c.rect(w, h, i, len(rows))
		if in.MouseMoved && r.Contains(in.MouseX, in.MouseY) {
			c.selected = i
		}
		if in.Clicked && r.Contains(in.ClickX, in.ClickY) {
			c.selected, activate = i, true
		}

	}
	if in.Pressed(gameui.KeyEscape) == true {
		c.back(st)
	} else if activate == true {

		label := rows[c.selected]
		if label == "BACK" || label == "CANCEL" || label == "MAIN MENU" || label == "SAVE AND QUIT" {
			c.back(st)
		} else if c.page == catalogPage {

			c.def = campaign.Catalog[c.selected]
			c.show(detailsPage)

		} else if c.page == selectPage {
			if c.unlocked(c.selected) == true {
				return actCourse
			}
		} else if label == "LEVEL SELECT" {
			c.show(selectPage)
		} else if label == "NEW GAME" && c.state.Snapshot().CampaignID != "" {
			c.show(confirmPage)
		} else {

			if label != "CONTINUE" {

				path, _ := campaign.DefaultPath()
				c.state = campaign.NewState(c.def.Fresh(), path)

			}
			return actCourse

		}

	}
	return actNone

}

func (c *campaignBrowser) back(st *menuState) {

	switch c.page {

	case catalogPage, resultsPage:
		st.screen = screenMain

	case detailsPage:
		c.show(catalogPage)

	default:
		c.show(detailsPage)

	}

}

func (c *campaignBrowser) play(g Host) (bool, error) {

	state := c.state
	id := state.Snapshot().LevelID
	if c.page == selectPage {

		id = c.def.Levels[c.selected]
		state = nil

	} else if err := state.Save(); err != nil {

		c.show(detailsPage)
		c.message = err.Error()
		return false, nil

	}
	quit, err := g.PlayCourse(levels.LevelID(id), state)
	if g.Window() != nil {

		g.Window().ReleaseMouse()
		g.Window().SetCursorVisible(true)

	}
	p := c.state.Snapshot()
	if state != nil && (p.LevelID != id || p.Lives <= 0) {
		c.show(resultsPage)
	} else if state != nil {
		c.show(detailsPage)
	}
	c.message = g.TakeLastMenuMessage()
	if err != nil {
		c.message = err.Error()
	}
	return quit, nil

}
