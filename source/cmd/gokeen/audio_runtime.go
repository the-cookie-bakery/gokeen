package main

import (
	"gokeen/assets"
	"gokeen/engine/audio"
	maths "gokeen/engine/mathematics"
	"gokeen/gameplay/session"
)

func (g *gameRuntime) playUISound(id string, volume float32) {
	if g.audio == nil {
		return
	}
	g.audio.PlayUI(audioClip(id), volume)
}

func (g *gameRuntime) startArenaAmbience() {
	if g.audio == nil {
		return
	}
	g.audio.Play(audioClip("sfx_ambience_arena"), audio.Params{
		Bus: audio.BusAmbience, Loop: true, Tag: "arena_ambience", Volume: 0.65, Priority: -10,
	})
}

func (g *gameRuntime) stopArenaAmbience() {
	if g.audio != nil {
		g.audio.StopTag("arena_ambience")
	}
}

func (g *gameRuntime) updateAudioListener(eye, aim maths.Vec3) {
	if g.audio != nil {
		g.audio.SetListener(eye, aim)
	}
}

func (g *gameRuntime) playLocalSound(id string, volume, pitch float32) {
	if g.audio == nil {
		return
	}
	g.audio.Play(audioClip(id), audio.Params{Volume: volume, Pitch: pitch, Bus: audio.BusSFX, Priority: 15})
}

func (g *gameRuntime) playSpatialSound(id string, pos maths.Vec3, volume, pitch, maxDist float32, priority int) {
	if g.audio == nil {
		return
	}
	g.audio.Play(audioClip(id), audio.Params{
		Volume: volume, Pitch: pitch, Spatial: true, Position: pos, MaxDistance: maxDist,
		Bus: audio.BusSFX, Priority: priority,
	})
}

// handleArenaAudioEvents maps authoritative gameplay events to weapon,
// monster, player, and UI sounds. Events from the local actor play dry and
// full-volume; other events are attenuated and panned in stereo.
func (g *gameRuntime) handleArenaAudioEvents(events []session.Event, localID session.ActorID, localSlot int, kindOf func(session.ActorID) session.ActorKind) {
	if g.audio == nil || len(events) == 0 {
		return
	}
	for _, ev := range events {
		switch ev.Type {
		case session.EventShot:
			pitch := 0.97 + float32(ev.Tick%7)*0.01
			if ev.Actor == localID {
				g.playLocalSound("sfx_laser_fire", 0.55, pitch)
			} else {
				g.playSpatialSound("sfx_laser_fire", ev.Origin, 0.52, pitch, 75, 10)
			}
			if ev.Target == 0 && ev.Normal.LengthSquared() > 0.01 {
				g.playSpatialSound("sfx_laser_impact_world", ev.Point, 0.42, 0.95+float32(ev.Tick%5)*0.02, 45, 8)
			}
		case session.EventHit:
			if ev.Target == localID {
				g.playLocalSound("sfx_keen_hurt", 0.65, 1.0)
				continue
			}
			if ev.Actor == localID {
				g.playLocalSound("sfx_hitmarker", 0.45, 1.0)
			}
			kind := kindOf(ev.Target)
			if ev.Headshot {
				g.playSpatialSound("sfx_laser_headshot", ev.Point, 0.62, 1.0, 45, 12)
			} else {
				g.playSpatialSound("sfx_laser_impact_flesh", ev.Point, 0.52, 1.0, 45, 12)
			}
			if kind == session.KindYorp {
				g.playSpatialSound("sfx_yorp_hurt", ev.Point, 0.42, 1.0, 36, 7)
			} else if kind == session.KindGarg {
				g.playSpatialSound("sfx_garg_hurt", ev.Point, 0.48, 1.0, 42, 8)
			}
		case session.EventKill:
			if ev.Target == localID {
				g.playLocalSound("sfx_keen_die", 0.8, 1.0)
				continue
			}
			kind := kindOf(ev.Target)
			switch kind {
			case session.KindYorp:
				g.playSpatialSound("sfx_yorp_die", ev.Point, 0.72, 0.96+float32(ev.Target%5)*0.02, 55, 18)
			case session.KindGarg:
				g.playSpatialSound("sfx_garg_die", ev.Point, 0.82, 0.97+float32(ev.Target%3)*0.02, 65, 20)
			case session.KindKeen:
				g.playSpatialSound("sfx_keen_die", ev.Point, 0.7, 1.0, 55, 18)
			}
		case session.EventYorpVoice:
			variant := int(ev.Actor%3) + 1
			ids := [3]string{"sfx_yorp_idle_1", "sfx_yorp_idle_2", "sfx_yorp_idle_3"}
			pitch := 0.94 + float32(ev.Actor%7)*0.02
			g.playSpatialSound(ids[variant-1], ev.Point, 0.34, pitch, 34, 4)
		case session.EventGargVoice:
			id := "sfx_garg_idle_1"
			if ev.Actor%2 == 0 {
				id = "sfx_garg_idle_2"
			}
			g.playSpatialSound(id, ev.Point, 0.46, 0.95+float32(ev.Actor%5)*0.02, 42, 5)
		case session.EventChargeStart:
			g.playSpatialSound("sfx_garg_windup", ev.Point, 0.78, 1.0, 48, 22)
		case session.EventChargeDash:
			g.playSpatialSound("sfx_garg_charge", ev.Point, 0.72, 1.0, 55, 22)
		case session.EventChargeImpact:
			g.playSpatialSound("sfx_garg_bite", ev.Point, 0.75, 0.9, 42, 22)
		case session.EventYorpAttack:
			g.playSpatialSound("sfx_yorp_attack", ev.Point, 0.52, 1.0, 30, 14)
		case session.EventGargBite:
			g.playSpatialSound("sfx_garg_bite", ev.Point, 0.62, 1.0, 36, 16)
		case session.EventReloadStart:
			if ev.Slot == localSlot || ev.Actor == localID {
				g.playLocalSound("sfx_reload_start", 0.42, 1.0)
			}
		case session.EventReloadDone:
			if ev.Slot == localSlot || ev.Actor == localID {
				g.playLocalSound("sfx_reload_done", 0.45, 1.0)
			}
		case session.EventEmpty:
			if ev.Slot == localSlot || ev.Actor == localID {
				g.playLocalSound("sfx_dryfire", 0.5, 1.0)
			}
		case session.EventRespawn:
			if ev.Actor == localID {
				g.playLocalSound("sfx_keen_respawn", 0.5, 1.0)
			} else {
				g.playSpatialSound("sfx_spawn", ev.Point, 0.42, 1.0, 40, 6)
			}
		case session.EventMatchWon:
			if ev.Team == session.TeamKeen {
				g.playLocalSound("sfx_match_win", 0.6, 1.0)
			} else {
				g.playLocalSound("sfx_match_lose", 0.6, 1.0)
			}
		}
	}
}

func audioClip(id string) assets.AudioClipID {
	return assets.AudioClipID(id)
}
