package fx

import "math"

// laserBurnSample returns alpha and scorched RGB for laser burn cells.
// Each cell is a single continuous scorch/ablation mark built from a
// noise-warped footprint, directional streaks and a few specks. There is no
// separated dark core or concentric rim, and peak opacity stays below opaque
// black so the surface texture remains visible through the burn.
func laserBurnSample(cell uint8, x, y float64) (alpha, cr, cg, cb float64) {

	seed := uint32(cell)*97 + 13
	variant := int(cell-CellLaserFloorA) % 2
	metal := cell == CellLaserMetalA || cell == CellLaserMetalB
	n1 := valueNoise(x*4.5+3.1, y*4.5+1.7, seed)
	n2 := valueNoise(x*11.0-2.0, y*11.0+4.0, seed+7)
	n3 := valueNoise(x*25.0, y*25.0, seed+19)

	// Noise-warped coordinates plus slight stretch along +Y (the decal quad is
	// stretched further along the incoming shot direction).
	wx := x*1.10 + (n1-0.5)*0.34
	wy := y*(0.80+0.08*float64(variant)) + (n2-0.5)*0.34
	r := math.Hypot(wx, wy)
	ang := math.Atan2(wy, wx)

	// Irregular footprint: monotonic falloff from an uneven, torn boundary.
	radius := 0.50 + 0.20*(n1-0.5) + 0.10*float64(variant) + 0.09*math.Sin(ang*3.0+float64(variant)*1.7)
	if radius < 0.24 {
		radius = 0.24
	}
	body := smoothstep(radius, radius*0.18, r)

	// Directional soot/ejecta smear biased toward one side.
	streak_dir := 1.25 + float64(variant)*1.35
	da := ang - streak_dir
	for da > math.Pi {
		da -= 2 * math.Pi
	}
	for da < -math.Pi {
		da += 2 * math.Pi
	}
	smear := math.Exp(-math.Pow(da/0.38, 2)) * smoothstep(1.0, 0.12, r) * smoothstep(0.04, 0.28, r)
	smear *= 0.35 + 0.65*n2

	// Sparse ash/ejecta specks outside the main footprint.
	speck := 0.0
	if r > 0.24 && r < 0.92 {
		speck = jitteredSpecks(x, y, 14.0, 0.84, seed+3) * 0.65
	}

	if metal == false {
		// Soft, grainy soot/char smear. No opaque center.
		alpha = body*(0.42+0.20*n2) + smear*0.24 + speck*0.42
		if alpha > 0.78 {
			alpha = 0.78
		}
		// Warm charcoal with subtle ash lightening at the impact zone; tone
		// varies smoothly without a core/rim boundary.
		ash := smoothstep(0.34, 0.02, r) * 0.035
		tone := 0.085 + 0.065*n2 + 0.03*n3 + ash
		if n3 > 0.80 && r < 0.55 {
			tone += 0.10 // small ash flecks
		}
		cr = tone + 0.050
		cg = tone + 0.028
		cb = tone + 0.012
		return

	}

	// Metal: irregular melted/scorched scrape with radial ablation streaks and
	// tiny pits, but no concentric heat rim. A one-sided warm heat tint gives
	// the impact a directional melt sheen.
	melt_dir := 0.65 + float64(variant)*2.15
	da = ang - melt_dir
	for da > math.Pi {
		da -= 2 * math.Pi
	}
	for da < -math.Pi {
		da += 2 * math.Pi
	}
	heat_side := math.Exp(-math.Pow(da/0.55, 2)) * smoothstep(radius*0.95, radius*0.15, r)
	streaks := 0.0
	for i := 0; i < 5; i++ {

		a := float64(i)*1.26 + 0.35 + float64(variant)*0.55
		d := math.Abs(ang - a)
		for d > math.Pi {
			d = math.Abs(d - 2*math.Pi)
		}
		s := math.Exp(-math.Pow(d/0.13, 2)) * smoothstep(0.95, 0.16, r) * smoothstep(0.05, 0.26, r)
		streaks += s * (0.35 + 0.65*hash2(i, int(seed%29), seed))

	}
	if streaks > 1 {
		streaks = 1
	}
	pit := 0.0
	if r > 0.22 && r < 0.9 {
		pit = jitteredSpecks(x, y, 19.0, 0.87, seed+5) * 0.55
	}
	alpha = body*(0.48+0.20*n2) + streaks*0.26 + pit*0.40
	if alpha > 0.82 {
		alpha = 0.82
	}
	tone := 0.075 + 0.060*n2 + 0.03*n3
	// One-sided heat tint (warm brown/grey) rather than a full ring.
	cr = tone + 0.050 + heat_side*0.12
	cg = tone + 0.032 + heat_side*0.07
	cb = tone + 0.022 + heat_side*0.04
	if n3 > 0.83 && r < 0.5 {
		cr, cg, cb = tone+0.24, tone+0.20, tone+0.16 // tiny slag glint
	}
	return

}
