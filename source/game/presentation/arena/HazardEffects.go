package arena

import "gokeen/engine/fx"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/renderers/vulkan"
import "gokeen/game/session"
import "gokeen/levels"

type HazardEffects struct {
	pulse  float32
	phase  int
	points []maths.Vec3
}

func (h *HazardEffects) Update(renderer *vulkan.Renderer, sys *fx.System, level *levels.Level, visuals []*Visual, eye maths.Vec3, dt float32) {

	h.pulse -= dt
	emit := h.pulse <= 0
	if emit == true {

		h.pulse = .07
		h.phase = (h.phase + 1) % 4
		for _, tile := range level.Tiles {

			if tile.Kind != levels.TileFire && tile.Kind != levels.TileWater {
				continue
			}
			center := tile.Position.Vector().Add(maths.V3(.5, 0, .5))
			if center.Sub(eye).LengthSquared() > 900 {
				continue
			}
			if tile.Kind == levels.TileFire {

				phase := int(tile.Position[0]+2*tile.Position[1]-tile.Position[2]) & 3
				fx.FirePulse(sys, center.Add(maths.V3(0, .14, 0)), phase == h.phase)

			} else {
				sys.ColdMist(center.Add(maths.V3(0, 1, 0)))
			}

		}

	}
	var boxes []vulkan.ShimmerPreviewBox
	var bites [8][4]float32
	count := 0
	for _, v := range visuals {

		if v == nil || v.actor == nil {
			continue
		}
		skin := v.hazardSkin()
		if skin == nil {
			continue
		}
		a := v.actor
		e := a.Effect
		if e.Kind != session.EffectFrozen && v.iceSize.Y > 0 {

			sys.ShatterIce(v.iceCenter, v.iceSize)
			v.iceSize = maths.Vec3{}

		}
		skin.SetTemperature(0)
		switch e.Kind {

		case session.EffectFrozen:
			if v.iceSize.Y == 0 {

				h.points = skin.PosePoints(h.points[:0])
				v.encloseIce(h.points)

			}
			frost := min(1, .15+e.Age*4)
			skin.SetTemperature(-frost)
			boxes = append(boxes, vulkan.ShimmerPreviewBox{
				Center: v.iceCenter, Size: v.iceSize, Ice: true, Cracks: float32(e.Cracks) / session.BreakoutPresses,
				Tint: [4]float32{1, 1, 1, frost},
			})

		case session.EffectBurn:
			heat := max(.04, 1-e.Age*.44)
			skin.SetTemperature(heat)
			if emit && heat > .09 && v.deadExploded == false {

				h.points = skin.PosePoints(h.points[:0])
				sys.Burn(h.points, heat)

			}

		case session.EffectBite:
			if int(e.TileIndex) < len(level.Tiles) && level.Tiles[e.TileIndex].Kind == levels.TilePatPat {

				center := level.Tiles[e.TileIndex].Position.Vector().Add(maths.V3(.5, .5, .5))
				pull := min(1, e.Age*3.4)
				scale := 1 - pull*pull
				model := maths.M4Translate(center.Scale(pull).Add(a.Center().Scale(1 - pull))).
					Mul(maths.M4Scale(maths.V3(scale, scale, scale))).
					Mul(maths.M4Translate(a.Center().Neg()))
				skin.SetTransform(model.Mul(skin.Transform()))
				if e.Age < .9 && count < len(bites) {

					bites[count] = [4]float32{center.X, center.Y, center.Z, min(.86, e.Age*3.6, (.9-e.Age)*3)}
					count++

				}

			}

		}

	}
	renderer.SetHazardEffects(boxes, bites)

}
