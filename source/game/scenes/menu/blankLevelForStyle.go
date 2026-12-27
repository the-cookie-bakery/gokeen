package menu

import "gokeen/levels"
import "encoding/json"

func blankLevelForStyle(id levels.LevelID, name, style string) *levels.Level {

	props, _ := json.Marshal(levels.SpawnProps{Slot: 1})
	return &levels.Level{
		FormatVersion: levels.FormatVersion,
		ID:            id,
		Name:          name,
		Style:         style,
		Metadata: levels.Metadata{
			Author: defaultPlayerName(),
			Notes:  "Created in the GoKeen editor.",
		},
		Environment: levels.Environment{
			Ambient: levels.RGBColor{0.20, 0.20, 0.24},
			Sun: &levels.Sun{
				Direction: levels.Vec3{-0.4, -1, 0.2},
				Color:     levels.RGBColor{1, 1, 1},
				Intensity: 1,
			},
		},
		Rules:    &levels.Rules{PogoAllowed: true, Runtime: levels.RuntimeSession},
		Geometry: []levels.GeometryInstance{},
		Tiles:    []levels.TileSpec{},
		Spawn:    levels.Spawn{Position: levels.Vec3{0, 0, 0}, Rotation: levels.Euler{}},
		Entities: []levels.EntitySpec{{
			ID: "keen_spawn_01", Type: "keen_spawn",
			Transform:  levels.TransformSpec{Position: levels.Vec3{0, 0, 0}, Rotation: levels.Euler{}},
			Properties: props,
		}},
		Lights:   []levels.LightSpec{},
		Triggers: []levels.TriggerSpec{},
	}

}
