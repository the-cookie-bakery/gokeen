package arena

import "fmt"
import "gokeen/levels"

// BuildLevel returns the embedded arena level document. Rules are explicit:
// pogo is disabled on this level.
func BuildLevel() *levels.Level {
	// Slots are side by side in the spawn alcove so co-op players do not stand
	// inside each other's first-person view. Slot 0 is the default single-player
	// spawn and is the first entry.
	keen_spawns := [][3]float32{
		{-37, 4, -2}, {-36, 4, -2},
		{-37, 4, 2}, {-36, 4, 2},
	}
	yorp_spawns := [][3]float32{
		{36, 4, -4}, {36, 4, 0}, {36, 4, 4},
		{18, 0, 14}, {17, 0, 14}, {18, 0, -14}, {17, 0, -14},
		{6, 0, 1}, {6, 0, -1},
	}
	// Forward tunnel markers come first so the initial Gargs contest the middle
	// early; later respawns rotate back through the nest markers.
	garg_spawns := [][3]float32{
		{18, 0, 14}, {18, 0, -14},
		{36, 4, -2}, {36, 4, 2}, {35, 4, 0},
	}
	type typed_spawn struct {
		kind string
		pos  [3]float32
	}
	vorticon_spawns := []typed_spawn{
		{"vorticon_guard_spawn", [3]float32{24, 0, -12}}, {"vorticon_guard_spawn", [3]float32{24, 0, 12}},
		{"vorticon_grunt_spawn", [3]float32{12, 0, -8}}, {"vorticon_grunt_spawn", [3]float32{12, 0, 8}},
		{"vorticon_ninja_spawn", [3]float32{18, 0, -14}}, {"vorticon_ninja_spawn", [3]float32{18, 0, 14}},
		{"vorticon_woman_spawn", [3]float32{28, 4, 0}}, {"vorticon_woman_spawn", [3]float32{36, 4, 0}},
	}
	var entities []levels.EntitySpec
	for i, p := range keen_spawns {
		entities = append(entities, spawnEntity(fmt.Sprintf("keen_spawn_%02d", i+1), "keen_spawn", p))
	}
	for i, p := range yorp_spawns {
		entities = append(entities, spawnEntity(fmt.Sprintf("yorp_spawn_%02d", i+1), "yorp_spawn", p))
	}
	for i, p := range garg_spawns {
		entities = append(entities, spawnEntity(fmt.Sprintf("garg_spawn_%02d", i+1), "garg_spawn", p))
	}
	for i, p := range vorticon_spawns {
		entities = append(entities, spawnEntity(fmt.Sprintf("%s_%02d", p.kind, i+1), p.kind, p.pos))
	}
	var lights []levels.LightSpec
	add_point := func(id string, pos [3]float32, col [3]float32, intensity, radius float32) {
		lights = append(lights, levels.LightSpec{
			ID: id, Type: levels.LightPoint,
			Transform: levels.TransformSpec{Position: vec3(pos)},
			Color:     levels.RGBColor{col[0], col[1], col[2]}, Intensity: intensity, Range: radius,
		})
	}
	warm := [3]float32{1.0, 0.72, 0.40}
	alien_warm := [3]float32{1.0, 0.56, 0.30}
	cyan := [3]float32{0.35, 0.78, 1.0}
	violet := [3]float32{0.78, 0.40, 1.0}
	// High-ground floodlights behind the spawn screens.
	add_point("light_high_keen_l", [3]float32{-31, 7, -4}, warm, 2.0, 17)
	add_point("light_high_keen_r", [3]float32{-31, 7, 4}, warm, 2.0, 17)
	add_point("light_high_alien_l", [3]float32{31, 7, -4}, alien_warm, 2.0, 17)
	add_point("light_high_alien_r", [3]float32{31, 7, 4}, alien_warm, 2.0, 17)
	// Ramp mouths: cyan on the Keen side, violet on the alien side.
	for _, z := range []float32{-8, 8} {

		add_point(fmt.Sprintf("light_ramp_keen_%+.0f", z), [3]float32{-18, 3, z}, cyan, 1.6, 13)
		add_point(fmt.Sprintf("light_ramp_alien_%+.0f", z), [3]float32{18, 3, z}, violet, 1.6, 13)

	}
	// Overlook under-lighting.
	add_point("light_overlook_keen", [3]float32{-21, 3, 0}, cyan, 1.5, 11)
	add_point("light_overlook_alien", [3]float32{21, 3, 0}, violet, 1.5, 11)
	// Central tunnel.
	for i, x := range []float32{-5, 0, 5} {
		add_point(fmt.Sprintf("light_center_%d", i), [3]float32{x, 3, 0}, [3]float32{0.62, 0.35, 1.0}, 1.4, 10)
	}
	// Side tunnels.
	for _, z := range []float32{-14, 14} {
		for i, x := range []float32{-12, -4, 4, 12} {

			c := cyan
			if x > 0 {
				c = violet
			}
			add_point(fmt.Sprintf("light_side_%+.0f_%d", z, i), [3]float32{x, 3, z}, c, 1.3, 10)

		}
	}
	// Maze cover markers.
	for i, x := range []float32{-7, 7} {

		c := cyan
		if x > 0 {
			c = violet
		}
		for j, z := range []float32{-7, 7} {
			add_point(fmt.Sprintf("light_maze_%d_%d", i, j), [3]float32{x, 2, z}, c, 1.0, 8)
		}

	}
	return &levels.Level{
		FormatVersion: levels.FormatVersion,
		ID:            LevelID,
		Style:         "arena",
		Name:          "Practice Arena",
		Metadata: levels.Metadata{
			Author: "gokeen",
			Notes:  "Symmetric team arena: high grounds at both ends, side tunnels, central tunnel, and a cover maze.",
			Tags:   []string{"arena", "team"},
		},
		Environment: levels.Environment{
			Ambient: levels.RGBColor{0.24, 0.25, 0.32},
			Sun: &levels.Sun{
				Direction: levels.Vec3{-0.50, -0.62, 0.35},
				Color:     levels.RGBColor{1.0, 0.88, 0.72},
				Intensity: 0.9,
			},
			Fog: &levels.Fog{
				Color: levels.RGBColor{0.12, 0.11, 0.24},
				Start: 52,
				End:   155,
			},
		},
		Rules:    &levels.Rules{PogoAllowed: false, Runtime: levels.RuntimeSession},
		Geometry: buildGeometry(),
		Spawn: levels.Spawn{
			Position: vec3(keen_spawns[0]),
			// Face along the spawn alcove toward its -Z exit; the spawn-screen
			// wall is on the player's right, so the first view is not a wall.
			Rotation: levels.Euler{0, 0, 0},
		},
		Entities: entities,
		Lights:   lights,
		Triggers: []levels.TriggerSpec{},
	}

}
