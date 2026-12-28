package arena

import "gokeen/engine/fx"
import maths "gokeen/engine/mathematics"
import "gokeen/engine/physics"
import "gokeen/game/session"

// handleArenaFX turns authoritative gameplay events into particles, tracers,
// impacts, blood splatter, floor decals, and transient light pulses.
func HandleFX(sys *fx.System, world *physics.Mesh, events []session.Event, localID session.ActorID, kind_of func(session.ActorID) session.ActorKind, muzzles MuzzleResolver, gore int) {

	if sys == nil {
		return
	}
	switch gore {

	case 0:
		sys.GoreScale = 0

	case 1:
		sys.GoreScale = 0.5

	default:
		sys.GoreScale = 1

	}
	for _, ev := range events {
		switch ev.Type {

		case session.EventShot:
			dir := ev.Direction
			if dir.LengthSquared() < 1e-6 {
				dir = maths.V3(0, 0, -1)
			}
			dir = dir.Normalize()
			right := dir.Cross(maths.V3(0, 1, 0))
			if right.LengthSquared() < 1e-6 {
				right = maths.V3(1, 0, 0)
			}
			right = right.Normalize()
			local := ev.Actor == localID
			offset := maths.V3(0, 0, 0)
			if local == true {
				offset = right.Scale(0.17).Add(maths.V3(0, -0.12, 0))
			}
			start := ev.Origin.Add(dir.Scale(0.7)).Add(offset)
			muzzle_pos := ev.Origin.Add(dir.Scale(0.55)).Add(offset)
			if point, ok := muzzles.Resolve(ev); ok == true {
				start, muzzle_pos = point, point
			}
			end := ev.Point
			if end.Sub(start).Length() > 0.08 {

				beam_col := [4]float32{0.25, 0.85, 1.0, 0.9}
				if local == true {
					beam_col = [4]float32{0.35, 0.95, 1.0, 0.95}
				}
				sys.Beam(start, end, 0.075, beam_col, 0.09)
				sys.Beam(start, end, 0.026, [4]float32{1, 1, 1, 0.95}, 0.07)

			}
			sys.MuzzleFlash(muzzle_pos, [4]float32{0.45, 0.88, 1.0, 0.95})
			if ev.Target == 0 && ev.Normal.LengthSquared() > 0.01 {
				sys.WorldImpactDirectional(ev.Point, ev.Normal, ev.Direction, [4]float32{0.45, 0.9, 1.0, 0.95}, surfaceForNormal(ev.Normal))
			}

		case session.EventShotBeam:
			dir := ev.Direction
			if dir.LengthSquared() < 1e-6 {
				continue
			}
			dir = dir.Normalize()
			start := ev.Origin
			end := ev.Point
			if end.Sub(start).Length() > 0.05 {

				beam_col := [4]float32{0.25, 0.85, 1.0, 0.9}
				if ev.Actor == localID {
					beam_col = [4]float32{0.35, 0.95, 1.0, 0.95}
				}
				sys.Beam(start, end, 0.075, beam_col, 0.09)
				sys.Beam(start, end, 0.026, [4]float32{1, 1, 1, 0.95}, 0.07)

			}
			if ev.Target == 0 && ev.Normal.LengthSquared() > 0.01 {
				sys.WorldImpactDirectional(ev.Point, ev.Normal, ev.Direction, [4]float32{0.45, 0.9, 1.0, 0.95}, surfaceForNormal(ev.Normal))
			}

		case session.EventPlasma:
			origin := ev.Origin
			if point, ok := muzzles.Resolve(ev); ok == true {
				origin = point
			}
			sys.Plasma(origin, ev.Direction.Scale(session.PlasmaSpeed), float32(session.PlasmaRange)/session.PlasmaSpeed)

		case session.EventPlasmaImpact:
			sys.PlasmaImpact(ev.Point, ev.Direction.Scale(-1))

		case session.EventElderCast:
			sys.ShimmerWave(ev.Point, ev.Direction.Scale(session.ElderWaveSpeed), session.ElderWaveLifetime)

		case session.EventElderWaveImpact:
			sys.ShimmerWaveImpact(ev.Point, ev.Direction.Scale(-1))

		case session.EventElderWaveHit:
			sys.ShimmerWaveImpact(ev.Point, ev.Direction.Scale(-1))

		case session.EventElderConjure:
			sys.SpawnGlow(ev.Point.Add(maths.V3(0, 0.8, 0)), [4]float32{1.0, 0.78, 0.32, 0.9}, 0.62, 0.28)
			sys.Beam(ev.Point.Add(maths.V3(0, 1.25, 0)), ev.Point.Add(maths.V3(0, 0.18, 0)), 0.055, [4]float32{1.0, 0.82, 0.45, 0.8}, 0.24)

		case session.EventHit:
			target_kind := kind_of(ev.Target)
			if target_kind == session.KindRobot {

				sys.WorldImpact(ev.Point, ev.Direction.Scale(-1), [4]float32{1, .64, .14, 1})
				continue

			}
			if isEnemyActorKind(target_kind) == true {
				spawnZapArcs(sys, ev, target_kind)
			}
			if gore == 0 {

				sys.SpawnGlow(ev.Point, [4]float32{1.0, 0.82, 0.45, 0.55}, 0.28, 0.08)
				continue

			}
			kind := target_kind
			col := bloodColor(kind)
			dir := ev.Direction
			if dir.LengthSquared() < 1e-6 {
				dir = ev.Normal
			}
			if ev.Target == localID {

				col = bloodColor(session.KindKeen)
				if dir.LengthSquared() < 1e-6 {
					dir = maths.V3(0, 0.4, 0)
				}

			}
			if dir.LengthSquared() < 1e-6 {
				dir = maths.V3(0, 0.5, -1)
			}
			sys.BloodHit(ev.Point, dir, col, ev.Headshot)
			sys.SpawnGlow(ev.Point, [4]float32{1.0, 0.86, 0.58, 0.42}, 0.26, 0.06)

		case session.EventKill:
			if kind_of(ev.Target) == session.KindRobot {

				sys.SpawnGlow(ev.Point, [4]float32{1, .46, .04, 1}, 2, .4)
				sys.WorldImpact(ev.Point, maths.V3(0, 1, 0), [4]float32{1, .7, .22, 1})
				sys.SpawnDust(ev.Point, [4]float32{.22, .25, .3, .85}, 24)

			}
			// The full death explosion is deferred until the 333 ms dying
			// animation finishes (spawnAlienExplosion); EventHit already
			// produces the initial wound spray.

		case session.EventChargeStart:
			// Ground telegraph ring plus eye/charge glow during the wind-up.
			sys.TelegraphRing(ev.Point, maths.V3(0, 1, 0), 2.6, 0.72, [4]float32{1.0, 0.24, 0.1, 0.78})
			sys.SpawnRing(ev.Point.Add(maths.V3(0, 0.08, 0)), [4]float32{1.0, 0.28, 0.12, 0.65}, 2.8, 0.32)
			dir := ev.Direction
			if dir.LengthSquared() > 1e-6 {
				dir = dir.Normalize()
			}
			sys.SpawnGlow(ev.Point.Add(dir.Scale(0.45)).Add(maths.V3(0, 1.35, 0)), [4]float32{1.0, 0.32, 0.12, 0.65}, 0.6, 0.4)
			sys.SpawnDust(ev.Point, [4]float32{0.62, 0.5, 0.44, 0.36}, 5)

		case session.EventChargeDash:
			// Skid/dust burst and a short dust trail as the Garg launches.
			dir := ev.Direction
			if dir.LengthSquared() > 1e-6 {
				dir = dir.Normalize()
			} else {
				dir = maths.V3(0, 0, -1)
			}
			for i := 0; i < 4; i++ {

				p := ev.Point.Add(dir.Scale(float32(i) * 0.75))
				sys.SpawnDust(p, [4]float32{0.62 - float32(i)*0.04, 0.52, 0.46, 0.35 - float32(i)*0.04}, 4)

			}
			sys.SpawnShockRing(ev.Point.Add(maths.V3(0, 0.45, 0)), [4]float32{1.0, 0.45, 0.18, 0.5}, 1.6, 0.2)
			sys.AddLight(ev.Point.Add(maths.V3(0, 1.0, 0)), [3]float32{1.0, 0.42, 0.16}, 7, 1.4, 0.14)

		case session.EventChargeImpact:
			sys.SpawnRing(ev.Point, [4]float32{1.0, 0.42, 0.15, 0.75}, 2.4, 0.24)
			sys.SpawnShockRing(ev.Point, [4]float32{1.0, 0.62, 0.28, 0.8}, 3.0, 0.26)
			sys.SpawnGlow(ev.Point, [4]float32{1.0, 0.55, 0.2, 0.7}, 0.8, 0.12)
			sys.SpawnDust(ev.Point, [4]float32{0.55, 0.45, 0.4, 0.34}, 8)

		case session.EventYorpAttack:
			origin := ev.Origin
			if origin.LengthSquared() < 0.0001 {

				dir := ev.Direction
				if dir.LengthSquared() < 1e-6 {
					dir = maths.V3(0, 0, -1)
				}
				origin = ev.Point.Sub(dir.Normalize().Scale(1.6)).Add(maths.V3(0, 0.2, 0))

			}
			sys.AcidSpit(origin, ev.Point, [4]float32{0.78, 0.95, 0.18, 0.95})

		case session.EventVorticonSpit:
			sys.AcidSpit(ev.Origin, ev.Point, [4]float32{1, .32, .03, 1})
			sys.SpawnGlow(ev.Origin, [4]float32{1, .52, .06, .9}, .65, .25)

		case session.EventBurn:
			sys.SpawnGlow(ev.Point, [4]float32{1, .27, .01, .85}, .78, .45)
			sys.SpawnDust(ev.Point, [4]float32{1, .46, .06, .9}, 10)

		case session.EventGargBite, session.EventVorticonSlash:
			sys.BiteSlash(ev.Point, [4]float32{1.0, 0.45, 0.2, 0.85})
			sys.SpawnGlow(ev.Point, [4]float32{1.0, 0.38, 0.2, 0.45}, 0.36, 0.11)

		case session.EventRespawn:
			sys.SpawnRing(ev.Point.Add(maths.V3(0, 0.08, 0)), [4]float32{0.4, 0.72, 1.0, 0.8}, 2.2, 0.42)
			sys.SpawnShockRing(ev.Point.Add(maths.V3(0, 0.1, 0)), [4]float32{0.55, 0.82, 1.0, 0.6}, 2.6, 0.35)
			sys.SpawnGlow(ev.Point.Add(maths.V3(0, 1.2, 0)), [4]float32{0.45, 0.8, 1.0, 0.65}, 1.1, 0.28)

		case session.EventSpawn:
			sys.SpawnGlow(ev.Point.Add(maths.V3(0, 0.8, 0)), [4]float32{0.55, 0.75, 1.0, 0.3}, 0.8, 0.25)

		}
	}

}
