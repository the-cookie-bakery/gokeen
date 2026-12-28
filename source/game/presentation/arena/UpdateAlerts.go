package arena

import "gokeen/engine/fx"
import maths "gokeen/engine/mathematics"
import "gokeen/game/session"
import "gokeen/levels"

// UpdateAlerts places each burst above the model, including antennae and hats.
func UpdateAlerts(sys *fx.System, visuals []*Visual, showcases []*ShowcaseVisual) {

	var sprites []fx.OverlaySprite
	add := func(a *session.Actor, remaining float32) {

		if a == nil || a.Alive == false || remaining <= 0 {
			return
		}
		height := float32(2.4)
		switch a.Kind {

		case session.KindKeen:
			height = 1.8

		case session.KindRobot:
			height = 2.2

		case session.KindYorp:
			height = 2

		case session.KindGarg:
			height = 2.9

		case session.KindVorticonElder:
			height = 2.84

		}
		age := session.AlertDuration - remaining
		scale := min(1.18*age/.1, 1+.18*max(0, 1-(age-.1)/.067), remaining/.1)
		sprites = append(sprites, fx.OverlaySprite{Center: a.Position.Add(maths.V3(0, height+.56, 0)), Radius: .48 * scale, Cell: fx.CellAlert})

	}
	for _, v := range visuals {
		if v != nil && v.actor != nil {
			add(v.actor, v.actor.AlertTimer)
		}
	}
	for _, sc := range showcases {
		if sc.State == levels.StateAlert {
			add(sc.Actor, session.AlertDuration/2)
		}
	}
	sys.SetOverlaySprites(sprites)

}
