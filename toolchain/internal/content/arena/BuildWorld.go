package arena

import "sort"

// BuildWorld describes the arena geometry. Coordinates are metres, X runs
// from the Keen high ground (-X) to the alien high ground (+X), Z is width,
// and Y is up. The layout is symmetric under a 180 degree rotation about Y
// (and in fact under both X and Z reflections) so neither side has a geometric
// advantage.
func BuildWorld() []primitive {

	var out []primitive
	add := func(p primitive) { out = append(out, p) }

	// Ground plane and perimeter walls. Every coordinate is an integer
	// multiple of levels.GridSize (1 m) so the arena shares the global grid.
	add(box(SlotFloor, -38, -1, -16, 38, 0, 16))
	add(box(SlotBorder, -39, -1, -16, -38, 12, 16))
	add(box(SlotBorder, 38, -1, -16, 39, 12, 16))
	add(box(SlotBorder, -39, -1, -17, 39, 12, -16))
	add(box(SlotBorder, -39, -1, 16, 39, 12, 17))

	// High-ground terraces and their protected rear spawn alcoves.
	for _, side := range []float32{-1, 1} {

		add(box(SlotHigh, side*38, 0, -16, side*24, 4, 16))
		add(box(SlotSpawn, side*34, 4, -6, side*33, 8, 6))
		// Low cover crates on the terrace, on both sides of the spawn screen exit.
		for _, zs := range []float32{-1, 1} {

			z0, z1 := zs*7, zs*9
			if z0 > z1 {
				z0, z1 = z1, z0
			}
			x0, x1 := side*29, side*27
			if x0 > x1 {
				x0, x1 = x1, x0
			}
			add(box(SlotCover, x0, 4, z0, x1, 5, z1))

		}

		// Two wide ramps from each terrace to the middle floor. The high edge
		// meets the terrace front at |X| = 24; the ramp runs 9 m into the middle.
		for _, zs := range []float32{-1, 1} {

			z0, z1 := zs*5, zs*10
			if z0 > z1 {
				z0, z1 = z1, z0
			}
			if side < 0 {
				add(ramp(SlotRamp, -24, 0, z0, -15, 4, z1, HighNegX))
			} else {
				add(ramp(SlotRamp, 15, 0, z0, 24, 4, z1, HighPosX))
			}

		}

		// Exposed central overlook projecting from each high ground. Supports
		// leave the space beneath open for movement.
		ox0, ox1 := side*18, side*24
		if ox0 > ox1 {
			ox0, ox1 = ox1, ox0
		}
		add(box(SlotOverlook, ox0, 3, -2, ox1, 4, 2))
		sx0, sx1 := side*18, side*19
		if sx0 > sx1 {
			sx0, sx1 = sx1, sx0
		}
		add(box(SlotWall, sx0, 0, -2, sx1, 3, -1))
		add(box(SlotWall, sx0, 0, 1, sx1, 3, 2))

	}

	// Central covered tunnel running through the middle of the map. Gaps in
	// both side walls create windows/exits into the surrounding cover maze.
	add(box(SlotTunnel, -8, 4, -3, 8, 5, 3))
	wall_spans := [][2]float32{{-8, -6}, {-2, 2}, {6, 8}}
	for _, span := range wall_spans {

		add(box(SlotTunnel, span[0], 0, 2, span[1], 4, 3))
		add(box(SlotTunnel, span[0], 0, -3, span[1], 4, -2))

	}

	// Cover maze around the central tunnel: four low crates and four taller
	// wall slabs, mirrored into all four quadrants.
	for _, xs := range []float32{-1, 1} {
		for _, zs := range []float32{-1, 1} {

			x0, x1 := xs*5, xs*7
			if x0 > x1 {
				x0, x1 = x1, x0
			}
			z0, z1 := zs*5, zs*7
			if z0 > z1 {
				z0, z1 = z1, z0
			}
			add(box(SlotCover, x0, 0, z0, x1, 1, z1))

			x0, x1 = xs*10, xs*11
			if x0 > x1 {
				x0, x1 = x1, x0
			}
			z0, z1 = zs*5, zs*8
			if z0 > z1 {
				z0, z1 = z1, z0
			}
			add(box(SlotWall, x0, 0, z0, x1, 4, z1))

		}
	}

	// Side tunnels along both long edges. Their outer wall is the perimeter
	// wall; inner wall segments leave several wide openings into the maze.
	inner_spans := [][2]float32{{-20, -14}, {-9, -4}, {0, 5}, {10, 20}}
	for _, zs := range []float32{-1, 1} {

		z0, z1 := zs*11, zs*12
		if z0 > z1 {
			z0, z1 = z1, z0
		}
		for _, span := range inner_spans {
			add(box(SlotTunnel, span[0], 0, z0, span[1], 4, z1))
		}
		rz0, rz1 := zs*11, zs*16
		if rz0 > rz1 {
			rz0, rz1 = rz1, rz0
		}
		add(box(SlotTunnel, -20, 4, rz0, 20, 5, rz1))

	}

	// Arena lighting comes from the level's invisible point lights (and optional
	// transparent or visible light tiles authored in the editor); the arena no
	// longer bakes visual-only 1x1 lamp cubes into its geometry.

	// Visual-only helper for the distant skyline silhouettes.
	lamp := func(slot Slot, x0, y0, z0, x1, y1, z1 float32) {

		p := box(slot, x0, y0, z0, x1, y1, z1)
		p.visualOnly = true
		add(p)

	}

	// Distant megastructure silhouettes beyond the perimeter walls break up the
	// skyline. They are visual-only, unreachable, and grid-aligned.
	towers := []struct {
		x0, z0, x1, z1, y1 float32
		alien              bool
	}{
		{-52, -30, -43, -22, 26, false},
		{-55, 20, -48, 27, 20, false},
		{44, -28, 52, -20, 25, true},
		{48, 18, 55, 25, 30, true},
		{-25, -35, -19, -29, 19, false},
		{20, 27, 27, 33, 23, true},
	}
	for _, t := range towers {

		lamp(SlotBorder, t.x0, -2, t.z0, t.x1, t.y1, t.z1)
		win_slot := SlotLampCool
		if t.alien == true {
			win_slot = SlotLampAlien
		}
		for _, y := range []float32{float32(int(t.y1) / 2), t.y1 - 4} {
			lamp(win_slot, t.x0-1, y, t.z0-1, t.x1+1, y+1, t.z1+1)
		}
		lamp(SlotBorder, t.x0, t.y1, t.z0, t.x0+1, t.y1+4, t.z0+1)

	}

	sort.SliceStable(out, func(i, j int) bool {

		if out[i].slot != out[j].slot {
			return out[i].slot < out[j].slot
		} else if out[i].kind != out[j].kind {
			return out[i].kind < out[j].kind
		} else if out[i].min.X != out[j].min.X {
			return out[i].min.X < out[j].min.X
		} else if out[i].min.Z != out[j].min.Z {
			return out[i].min.Z < out[j].min.Z
		} else {
			return out[i].min.Y < out[j].min.Y
		}

	})
	return out

}
