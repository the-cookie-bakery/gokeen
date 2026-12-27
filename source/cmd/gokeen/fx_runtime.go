package main

import (
	"gokeen/engine/fx"
	maths "gokeen/engine/mathematics"
	"gokeen/engine/physics"
	"gokeen/engine/renderers/vulkan"
	"gokeen/gameplay/session"
)

func (g *gameRuntime) applyFXLights(sys *fx.System) {
	if sys == nil {
		g.renderer.SetDynamicLights(nil)
		return
	}
	active := sys.ActiveLights()
	if len(active) == 0 {
		g.renderer.SetDynamicLights(nil)
		return
	}
	out := make([]vulkan.DynamicLight, 0, len(active))
	for _, l := range active {
		out = append(out, vulkan.DynamicLight{
			Position: l.Position, Color: l.Color, Radius: l.Radius, Intensity: l.Intensity,
		})
	}
	g.renderer.SetDynamicLights(out)
}

func bloodColor(kind session.ActorKind) [4]float32 {
	switch kind {
	case session.KindYorp:
		return [4]float32{0.95, 0.80, 0.07, 0.95} // acidic yellow ichor
	case session.KindGarg:
		return [4]float32{0.62, 0.035, 0.025, 0.95} // deep red blood
	default:
		return [4]float32{0.76, 0.065, 0.045, 0.95}
	}
}

func surfaceForNormal(n maths.Vec3) fx.Surface {
	if n.Y > 0.65 {
		return fx.SurfaceFloor
	}
	if n.Y < -0.65 {
		return fx.SurfaceCeiling
	}
	return fx.SurfaceWall
}

func arcUnit(x uint64) float32 {
	return float32((x>>40)&0xffffff) / float32(1<<24)
}

// spawnZapArcs creates the external half of electrocution: short branching
// discharges around the target plus sparks and a cold light pulse. The
// surface filaments are drawn by the skinned material shader.
func spawnZapArcs(sys *fx.System, ev session.Event, kind session.ActorKind) {
	if sys == nil {
		return
	}
	size := float32(0.55)
	if kind == session.KindGarg {
		size = 0.95
	} else if kind == session.KindVorticon {
		size = 0.68
	}
	seed := mixUint64(uint64(ev.Tick)*0x9e3779b97f4a7c15, uint64(ev.Target)*0xbf58476d1ce4e5b9^uint64(ev.Actor))
	center := ev.Point
	for i := 0; i < 6; i++ {
		s := mixUint64(seed, uint64(i+1)*0x94d049bb133111eb)
		offA := maths.V3((arcUnit(s)-0.5)*size*2.0, (arcUnit(s>>7)-0.35)*size*1.8, (arcUnit(s>>14)-0.5)*size*2.0)
		offB := maths.V3((arcUnit(s>>21)-0.5)*size*2.0, (arcUnit(s>>28)-0.35)*size*1.8, (arcUnit(s>>35)-0.5)*size*2.0)
		start := center.Add(offA)
		end := center.Add(offB)
		if i >= 4 {
			// Two arcs jump toward the floor to ground the discharge.
			end = maths.V3(end.X, center.Y-size*0.9, end.Z)
		}
		sys.LightningArc(start, end, mixUint64(seed, uint64(i+17)), 0.024+0.012*arcUnit(s>>45), 0.11+0.08*arcUnit(s>>49))
	}
	sys.SpawnGlow(center, [4]float32{0.55, 0.86, 1.0, 0.66}, 0.30+size*0.35, 0.12)
	sys.AddLight(center, [3]float32{0.30, 0.64, 1.0}, 6.0+size*5.0, 2.1, 0.16)
}

// spawnAlienExplosion plays the delayed gore blast when an alien's death
// animation finishes. Gore Off gets a clean energy burst instead of blood.
func (g *gameRuntime) spawnAlienExplosion(sys *fx.System, world *physics.Mesh, a *session.Actor) {
	if sys == nil || a == nil {
		return
	}
	switch g.settings.Gore {
	case 0:
		sys.GoreScale = 0
	case 1:
		sys.GoreScale = 0.5
	default:
		sys.GoreScale = 1
	}
	big := a.Kind == session.KindGarg
	// The corpse has already fallen; center the splatter on the ground body.
	center := a.Position.Add(maths.V3(0, 0.45, 0))
	if big {
		center = a.Position.Add(maths.V3(0, 0.70, 0))
	} else if a.Kind == session.KindVorticon {
		center = a.Position.Add(maths.V3(0, 0.55, 0))
	}
	col := bloodColor(a.Kind)
	if g.settings.Gore == 0 {
		sys.SpawnShockRing(center, [4]float32{0.95, 0.72, 0.42, 0.8}, 3.0, 0.26)
		sys.SpawnRing(center, [4]float32{1.0, 0.65, 0.32, 0.65}, 2.4, 0.3)
		sys.SpawnGlow(center, [4]float32{1.0, 0.72, 0.38, 0.75}, 1.1, 0.22)
		sys.SpawnDust(a.Position, [4]float32{0.5, 0.45, 0.4, 0.35}, 6)
		return
	}
	sys.BloodExplode(world, a.Position, col, big)
}

// handleArenaFX turns authoritative gameplay events into particles, tracers,
// impacts, blood splatter, floor decals, and transient light pulses.
func (g *gameRuntime) handleArenaFX(sys *fx.System, world *physics.Mesh, events []session.Event, localID session.ActorID, kindOf func(session.ActorID) session.ActorKind) {
	if sys == nil {
		return
	}
	switch g.settings.Gore {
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
			if local {
				offset = right.Scale(0.17).Add(maths.V3(0, -0.12, 0))
			}
			start := ev.Origin.Add(dir.Scale(0.7)).Add(offset)
			end := ev.Point
			if end.Sub(start).Length() > 0.08 {
				beamCol := [4]float32{0.25, 0.85, 1.0, 0.9}
				if local {
					beamCol = [4]float32{0.35, 0.95, 1.0, 0.95}
				}
				sys.Beam(start, end, 0.075, beamCol, 0.09)
				sys.Beam(start, end, 0.026, [4]float32{1, 1, 1, 0.95}, 0.07)
			}
			muzzlePos := ev.Origin.Add(dir.Scale(0.55)).Add(offset)
			sys.MuzzleFlash(muzzlePos, [4]float32{0.45, 0.88, 1.0, 0.95})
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
				beamCol := [4]float32{0.25, 0.85, 1.0, 0.9}
				if ev.Actor == localID {
					beamCol = [4]float32{0.35, 0.95, 1.0, 0.95}
				}
				sys.Beam(start, end, 0.075, beamCol, 0.09)
				sys.Beam(start, end, 0.026, [4]float32{1, 1, 1, 0.95}, 0.07)
			}
			if ev.Target == 0 && ev.Normal.LengthSquared() > 0.01 {
				sys.WorldImpactDirectional(ev.Point, ev.Normal, ev.Direction, [4]float32{0.45, 0.9, 1.0, 0.95}, surfaceForNormal(ev.Normal))
			}
		case session.EventHit:
			targetKind := kindOf(ev.Target)
			if isEnemyActorKind(targetKind) {
				spawnZapArcs(sys, ev, targetKind)
			}
			if g.settings.Gore == 0 {
				sys.SpawnGlow(ev.Point, [4]float32{1.0, 0.82, 0.45, 0.55}, 0.28, 0.08)
				continue
			}
			kind := targetKind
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
		case session.EventGargBite:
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

// addActorBlobShadow queues a grounding contact shadow beneath a visible actor.
// It is subtle when the sun shadow map already covers the actor and becomes the
// primary fallback outside the shadow cascades or when shadows are disabled.
func (g *gameRuntime) addActorBlobShadow(sys *fx.System, world *physics.Mesh, a *session.Actor) {
	if sys == nil || world == nil || a == nil || !a.Alive {
		return
	}
	radius := float32(0.9)
	switch a.Kind {
	case session.KindKeen:
		radius = 0.95
	case session.KindYorp:
		radius = 0.62
	case session.KindGarg:
		radius = 1.2
	}
	origin := a.Position.Add(maths.V3(0, 0.25, 0))
	hit, ok := world.Raycast(maths.NewRay(origin, maths.V3(0, -1, 0)), 12)
	if !ok || hit.Normal.Y < 0.5 {
		return
	}
	height := origin.Y - hit.Point.Y
	if height < 0 {
		height = 0
	}
	alpha := float32(0.42)
	if height > 0.25 {
		alpha *= clamp(1-(height-0.25)/5.0, 0, 1)
	}
	if alpha <= 0.01 {
		return
	}
	if g.renderer != nil && g.renderer.ShadowCoversPoint(a.Position) {
		alpha *= 0.3
	}
	sys.AddBlobShadow(hit.Point, hit.Normal, radius*(1+height*0.06), alpha)
}
