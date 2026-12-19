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
				sys.WorldImpact(ev.Point, ev.Normal, [4]float32{0.45, 0.9, 1.0, 0.95})
			}
		case session.EventHit:
			if g.settings.Gore == 0 {
				sys.SpawnGlow(ev.Point, [4]float32{1.0, 0.82, 0.45, 0.55}, 0.28, 0.08)
				continue
			}
			kind := kindOf(ev.Target)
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
		case session.EventKill:
			if g.settings.Gore == 0 {
				sys.SpawnRing(ev.Point.Add(maths.V3(0, 0.5, 0)), [4]float32{1.0, 0.6, 0.25, 0.65}, 1.4, 0.22)
				continue
			}
			kind := kindOf(ev.Target)
			col := bloodColor(kind)
			big := kind == session.KindGarg
			if ev.Target == localID {
				col = bloodColor(session.KindKeen)
				big = false
			}
			sys.BloodDeath(world, ev.Point, col, big)
		case session.EventChargeStart:
			sys.SpawnRing(ev.Point.Add(maths.V3(0, 0.08, 0)), [4]float32{1.0, 0.28, 0.12, 0.8}, 3.2, 0.38)
			sys.SpawnDust(ev.Point, [4]float32{0.62, 0.5, 0.44, 0.36}, 7)
		case session.EventChargeImpact:
			sys.SpawnRing(ev.Point, [4]float32{1.0, 0.42, 0.15, 0.75}, 2.4, 0.24)
			sys.SpawnGlow(ev.Point, [4]float32{1.0, 0.55, 0.2, 0.7}, 0.7, 0.12)
			sys.SpawnDust(ev.Point, [4]float32{0.55, 0.45, 0.4, 0.3}, 5)
		case session.EventYorpAttack, session.EventGargBite:
			sys.SpawnGlow(ev.Point, [4]float32{1.0, 0.38, 0.2, 0.55}, 0.36, 0.11)
		case session.EventRespawn:
			sys.SpawnRing(ev.Point.Add(maths.V3(0, 0.08, 0)), [4]float32{0.4, 0.72, 1.0, 0.8}, 2.2, 0.42)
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
