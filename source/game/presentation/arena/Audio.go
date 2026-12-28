package arena

import "gokeen/engine/audio"
import maths "gokeen/engine/mathematics"
import "gokeen/game/session"

type Audio struct {
	Mixer *audio.Mixer
}

func NewAudio(m *audio.Mixer) *Audio {
	return &Audio{Mixer: m}
}

func (g *Audio) playUISound(id string, volume float32) {
	PlayUI(g.mixer(), id, volume)
}

func (g *Audio) mixer() *audio.Mixer {

	if g == nil {
		return nil
	}
	return g.Mixer

}

func (g *Audio) StartArenaAmbience() {

	if g.mixer() == nil {
		return
	}
	g.Mixer.Play(audioClip("shared/audio/audio/ambience_arena"), audio.Params{
		Bus: audio.BusAmbience, Loop: true, Tag: "arena_ambience", Volume: 0.65, Priority: -10,
	})

}

func (g *Audio) StopArenaAmbience() {
	if g.mixer() != nil {
		g.Mixer.StopTag("arena_ambience")
	}
}

func (g *Audio) UpdateAudioListener(eye, aim maths.Vec3) {
	if g.mixer() != nil {
		g.Mixer.SetListener(eye, aim)
	}
}

func (g *Audio) playLocalSound(id string, volume, pitch float32) {

	if g.mixer() == nil {
		return
	}
	g.Mixer.Play(audioClip(id), audio.Params{Volume: volume, Pitch: pitch, Bus: audio.BusSFX, Priority: 15})

}

func (g *Audio) playSpatialSound(id string, pos maths.Vec3, volume, pitch, max_dist float32, priority int) {

	if g.mixer() == nil {
		return
	}
	g.Mixer.Play(audioClip(id), audio.Params{
		Volume: volume, Pitch: pitch, Spatial: true, Position: pos, MaxDistance: max_dist,
		Bus: audio.BusSFX, Priority: priority,
	})

}

// handleArenaAudioEvents maps authoritative gameplay events to weapon,
// monster, player, and UI sounds. Events from the local actor play dry and
// full-volume; other events are attenuated and panned in stereo.
func (g *Audio) HandleEvents(events []session.Event, localID session.ActorID, local_slot int, kind_of func(session.ActorID) session.ActorKind) {

	if g.mixer() == nil || len(events) == 0 {
		return
	}
	for _, ev := range events {
		switch ev.Type {

		case session.EventPlasma:
			g.playSpatialSound("shared/audio/audio/enemy_robot_plasma", ev.Origin, .56, 1, 65, 12)

		case session.EventShot:
			pitch := 0.97 + float32(ev.Tick%7)*0.01
			if kind_of(ev.Actor) == session.KindVorticonGrunt {
				g.playSpatialSound("shared/audio/audio/enemy_vorticon_grunt_zap", ev.Origin, .56, pitch, 75, 10)
			} else if ev.Actor == localID {
				g.playLocalSound("shared/audio/audio/weapon_laser_fire", 0.55, pitch)
			} else {
				g.playSpatialSound("shared/audio/audio/weapon_laser_fire", ev.Origin, 0.52, pitch, 75, 10)
			}
			if ev.Target == 0 && ev.Normal.LengthSquared() > 0.01 {
				g.playSpatialSound("shared/audio/audio/weapon_laser_impact_world", ev.Point, 0.42, 0.95+float32(ev.Tick%5)*0.02, 45, 8)
			}

		case session.EventHit:
			if ev.Target == localID {

				g.playLocalSound("shared/audio/audio/character_keen_hurt", 0.65, 1.0)
				continue

			}
			if ev.Actor == localID {
				g.playLocalSound("shared/audio/audio/effect_hitmarker", 0.45, 1.0)
			}
			kind := kind_of(ev.Target)
			if ev.Headshot == true {
				g.playSpatialSound("shared/audio/audio/weapon_laser_headshot", ev.Point, 0.62, 1.0, 45, 12)
			} else {
				g.playSpatialSound("shared/audio/audio/weapon_laser_impact_flesh", ev.Point, 0.52, 1.0, 45, 12)
			}
			if kind == session.KindYorp {
				g.playSpatialSound("shared/audio/audio/enemy_yorp_hurt", ev.Point, 0.42, 1.0, 36, 7)
			} else if kind == session.KindGarg {
				g.playSpatialSound("shared/audio/audio/enemy_garg_hurt", ev.Point, 0.48, 1.0, 42, 8)
			}

		case session.EventKill:
			if ev.Target == localID {

				g.playLocalSound("shared/audio/audio/character_keen_die", 0.8, 1.0)
				continue

			}
			kind := kind_of(ev.Target)
			switch kind {

			case session.KindYorp:
				g.playSpatialSound("shared/audio/audio/enemy_yorp_die", ev.Point, 0.72, 0.96+float32(ev.Target%5)*0.02, 55, 18)

			case session.KindRobot:
				g.playSpatialSound("shared/audio/audio/enemy_robot_break", ev.Point, .82, 1, 65, 20)

			case session.KindGarg:
				g.playSpatialSound("shared/audio/audio/enemy_garg_die", ev.Point, 0.82, 0.97+float32(ev.Target%3)*0.02, 65, 20)

			case session.KindKeen:
				g.playSpatialSound("shared/audio/audio/character_keen_die", ev.Point, 0.7, 1.0, 55, 18)

			}

		case session.EventYorpVoice:
			variant := int(ev.Actor%3) + 1
			ids := [3]string{"shared/audio/audio/enemy_yorp_idle_1", "shared/audio/audio/enemy_yorp_idle_2", "shared/audio/audio/enemy_yorp_idle_3"}
			pitch := 0.94 + float32(ev.Actor%7)*0.02
			g.playSpatialSound(ids[variant-1], ev.Point, 0.34, pitch, 34, 4)

		case session.EventGargVoice:
			id := "shared/audio/audio/enemy_garg_idle_1"
			if ev.Actor%2 == 0 {
				id = "shared/audio/audio/enemy_garg_idle_2"
			}
			g.playSpatialSound(id, ev.Point, 0.46, 0.95+float32(ev.Actor%5)*0.02, 42, 5)

		case session.EventChargeStart:
			g.playSpatialSound("shared/audio/audio/enemy_garg_windup", ev.Point, 0.78, 1.0, 48, 22)

		case session.EventChargeDash:
			g.playSpatialSound("shared/audio/audio/enemy_garg_charge", ev.Point, 0.72, 1.0, 55, 22)

		case session.EventChargeImpact:
			g.playSpatialSound("shared/audio/audio/enemy_garg_bite", ev.Point, 0.75, 0.9, 42, 22)

		case session.EventYorpAttack:
			g.playSpatialSound("shared/audio/audio/enemy_yorp_attack", ev.Point, 0.52, 1.0, 30, 14)

		case session.EventVorticonSlash:
			id := "shared/audio/audio/enemy_vorticon_guard_slash"
			if kind_of(ev.Actor) == session.KindVorticonNinja {
				id = "shared/audio/audio/enemy_vorticon_ninja_slash"
			}
			g.playSpatialSound(id, ev.Point, .62, 1, 36, 16)

		case session.EventVorticonSpit:
			g.playSpatialSound("shared/audio/audio/enemy_vorticon_woman_spit", ev.Origin, .68, 1, 42, 16)

		case session.EventGargBite:
			g.playSpatialSound("shared/audio/audio/enemy_garg_bite", ev.Point, 0.62, 1.0, 36, 16)

		case session.EventReloadStart:
			if ev.Slot == local_slot || ev.Actor == localID {
				g.playLocalSound("shared/audio/audio/weapon_reload_start", 0.42, 1.0)
			}

		case session.EventReloadDone:
			if ev.Slot == local_slot || ev.Actor == localID {
				g.playLocalSound("shared/audio/audio/weapon_reload_done", 0.45, 1.0)
			}

		case session.EventEmpty:
			if ev.Slot == local_slot || ev.Actor == localID {
				g.playLocalSound("shared/audio/audio/weapon_dryfire", 0.5, 1.0)
			}

		case session.EventRespawn:
			if ev.Actor == localID {
				g.playLocalSound("shared/audio/audio/character_keen_respawn", 0.5, 1.0)
			} else {
				g.playSpatialSound("shared/audio/audio/effect_spawn", ev.Point, 0.42, 1.0, 40, 6)
			}

		case session.EventMatchWon:
			if ev.Team == session.TeamKeen {
				g.playLocalSound("shared/audio/audio/ui_match_win", 0.6, 1.0)
			} else {
				g.playLocalSound("shared/audio/audio/ui_match_lose", 0.6, 1.0)
			}

		}
	}

}
