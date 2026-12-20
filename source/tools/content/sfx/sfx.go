// Package sfx procedurally synthesizes the game's sound effects and writes
// them into the runtime asset pack. The legacy assets contain no audio files,
// so all clips are deterministic first-party synthesis.
package sfx

import (
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"

	"gokeen/assets"
)

type Definition struct {
	ID      assets.AudioClipID
	Name    string
	Group   string
	Samples []float32
}

// Clips returns the complete generated sound set in deterministic order.
func Clips() []Definition {
	defs := []Definition{
		// Pulse rifle.
		{ID: "shared/audio/audio/weapon_laser_fire", Group: "weapon", Name: "laser fire", Samples: func() []float32 {
			return build(0.24, func(d []float32) {
				addTone(d, 0, 0.22, 1150, 240, 0.55, waveSaw, 1.7)
				addTone(d, 0, 0.18, 2300, 520, 0.22, waveSine, 2.4)
				addTone(d, 0, 0.24, 180, 80, 0.28, waveSquare, 2.0)
				addNoise(d, 0, 0.045, 0.30, 0x1234567, 2.5, 1.0, true)
				addNoise(d, 0.03, 0.18, 0.08, 0x7654321, 1.5, 0.35, false)
			}, 0.9)
		}()},
		{ID: "shared/audio/audio/weapon_laser_impact_world", Group: "weapon", Name: "laser impact wall", Samples: func() []float32 {
			return build(0.18, func(d []float32) {
				addNoise(d, 0, 0.09, 0.5, 0x55aa11, 2.6, 1.0, true)
				addTone(d, 0, 0.16, 1600, 620, 0.35, waveSine, 3.0)
				addTone(d, 0, 0.08, 320, 180, 0.25, waveSquare, 2.0)
			}, 0.85)
		}()},
		{ID: "shared/audio/audio/weapon_laser_impact_flesh", Group: "weapon", Name: "laser impact flesh", Samples: func() []float32 {
			return build(0.2, func(d []float32) {
				addNoise(d, 0, 0.14, 0.50, 0x9e3779b9, 2.0, 0.22, false)
				addNoise(d, 0, 0.05, 0.35, 0x11223344, 3.0, 0.8, false)
				addThump(d, 0, 0.16, 130, 55, 0.55)
			}, 0.86)
		}()},
		{ID: "shared/audio/audio/weapon_laser_headshot", Group: "weapon", Name: "laser headshot", Samples: func() []float32 {
			return build(0.22, func(d []float32) {
				addNoise(d, 0, 0.05, 0.6, 0x99887766, 3.2, 1.0, true)
				addTone(d, 0, 0.12, 1900, 850, 0.35, waveTriangle, 3.0)
				addNoise(d, 0.015, 0.16, 0.42, 0xabcdef01, 2.0, 0.2, false)
				addThump(d, 0, 0.18, 150, 60, 0.5)
			}, 0.9)
		}()},
		{ID: "shared/audio/audio/weapon_dryfire", Group: "weapon", Name: "dry fire", Samples: func() []float32 {
			return build(0.09, func(d []float32) {
				addNoise(d, 0, 0.012, 0.6, 0x10101, 2, 1.0, true)
				addTone(d, 0, 0.08, 340, 220, 0.28, waveSquare, 3.0)
			}, 0.6)
		}()},
		{ID: "shared/audio/audio/weapon_reload_start", Group: "weapon", Name: "reload start", Samples: func() []float32 {
			return build(0.2, func(d []float32) {
				addNoise(d, 0, 0.025, 0.55, 0x2222, 2, 1.0, true)
				addThump(d, 0.01, 0.12, 190, 100, 0.35)
				addTone(d, 0.05, 0.12, 420, 720, 0.2, waveTriangle, 1.5)
			}, 0.65)
		}()},
		{ID: "shared/audio/audio/weapon_reload_done", Group: "weapon", Name: "reload done", Samples: func() []float32 {
			return build(0.24, func(d []float32) {
				addNoise(d, 0, 0.08, 0.3, 0x3333, 1.5, 0.4, false)
				addNoise(d, 0.12, 0.02, 0.55, 0x4444, 2, 1.0, true)
				addTone(d, 0.12, 0.1, 760, 1180, 0.3, waveSine, 2.0)
				addThump(d, 0.12, 0.08, 210, 120, 0.3)
			}, 0.7)
		}()},
		// Yorp.
		{ID: "shared/audio/audio/enemy_yorp_idle_1", Group: "enemy", Name: "yorp chatter 1", Samples: func() []float32 {
			return build(0.3, func(d []float32) {
				addTone(d, 0, 0.14, 640, 980, 0.45, waveTriangle, 1.2)
				addTone(d, 0.13, 0.15, 980, 700, 0.38, waveTriangle, 1.5)
				addVibrato(d, 0.02, 0.25, 900, 1000, 24, 0.02, 0.12, waveSine, 1.2)
			}, 0.55)
		}()},
		{ID: "shared/audio/audio/enemy_yorp_idle_2", Group: "enemy", Name: "yorp chatter 2", Samples: func() []float32 {
			return build(0.32, func(d []float32) {
				addTone(d, 0, 0.11, 540, 860, 0.4, waveTriangle, 1.2)
				addTone(d, 0.1, 0.1, 860, 600, 0.35, waveTriangle, 1.3)
				addTone(d, 0.21, 0.1, 600, 780, 0.3, waveTriangle, 1.5)
			}, 0.5)
		}()},
		{ID: "shared/audio/audio/enemy_yorp_idle_3", Group: "enemy", Name: "yorp chatter 3", Samples: func() []float32 {
			return build(0.26, func(d []float32) {
				addTone(d, 0, 0.08, 780, 1050, 0.4, waveSine, 1.2)
				addTone(d, 0.07, 0.08, 700, 950, 0.35, waveSine, 1.3)
				addTone(d, 0.15, 0.1, 880, 620, 0.3, waveSine, 1.5)
			}, 0.5)
		}()},
		{ID: "shared/audio/audio/enemy_yorp_alert", Group: "enemy", Name: "yorp alert", Samples: func() []float32 {
			return build(0.34, func(d []float32) {
				addVibrato(d, 0, 0.32, 520, 1450, 28, 0.04, 0.5, waveSaw, 1.0)
				addTone(d, 0, 0.3, 1040, 1900, 0.18, waveTriangle, 1.5)
			}, 0.65)
		}()},
		{ID: "shared/audio/audio/enemy_yorp_attack", Group: "enemy", Name: "yorp attack", Samples: func() []float32 {
			return build(0.2, func(d []float32) {
				addTone(d, 0, 0.18, 760, 280, 0.45, waveSquare, 1.8)
				addVibrato(d, 0, 0.16, 900, 650, 45, 0.12, 0.2, waveSaw, 1.5)
				addNoise(d, 0, 0.05, 0.25, 0x5f5f, 2.4, 0.7, false)
			}, 0.7)
		}()},
		{ID: "shared/audio/audio/enemy_yorp_hurt", Group: "enemy", Name: "yorp hurt", Samples: func() []float32 {
			return build(0.24, func(d []float32) {
				addTone(d, 0, 0.2, 1250, 520, 0.45, waveTriangle, 1.4)
				addTone(d, 0.04, 0.16, 620, 300, 0.22, waveSaw, 1.8)
				addNoise(d, 0, 0.06, 0.2, 0xabc, 2.0, 0.5, false)
			}, 0.65)
		}()},
		{ID: "shared/audio/audio/enemy_yorp_die", Group: "enemy", Name: "yorp die", Samples: func() []float32 {
			return build(0.48, func(d []float32) {
				addVibrato(d, 0, 0.32, 1350, 300, 34, 0.08, 0.45, waveTriangle, 1.2)
				addTone(d, 0.05, 0.26, 760, 190, 0.2, waveSaw, 1.8)
				addNoise(d, 0.16, 0.24, 0.38, 0xdeadbeef, 1.8, 0.2, false)
				addThump(d, 0.18, 0.2, 120, 55, 0.35)
			}, 0.75)
		}()},
		// Garg.
		{ID: "shared/audio/audio/enemy_garg_idle_1", Group: "enemy", Name: "garg growl 1", Samples: func() []float32 {
			return build(0.85, func(d []float32) {
				addVibrato(d, 0, 0.8, 68, 58, 5.5, 0.06, 0.4, waveSaw, 0.7)
				addVibrato(d, 0, 0.8, 136, 112, 5.5, 0.04, 0.2, waveSquare, 1.0)
				addNoise(d, 0, 0.75, 0.15, 0x7777, 0.7, 0.12, false)
			}, 0.7)
		}()},
		{ID: "shared/audio/audio/enemy_garg_idle_2", Group: "enemy", Name: "garg growl 2", Samples: func() []float32 {
			return build(0.95, func(d []float32) {
				addVibrato(d, 0, 0.9, 58, 76, 4.2, 0.08, 0.4, waveSaw, 0.8)
				addVibrato(d, 0, 0.9, 116, 150, 4.2, 0.05, 0.2, waveSaw, 1.2)
				addNoise(d, 0, 0.85, 0.16, 0x8888, 0.8, 0.15, false)
			}, 0.7)
		}()},
		{ID: "shared/audio/audio/enemy_garg_alert", Group: "enemy", Name: "garg alert", Samples: func() []float32 {
			return build(0.58, func(d []float32) {
				addVibrato(d, 0, 0.55, 82, 165, 8.0, 0.07, 0.45, waveSaw, 0.9)
				addVibrato(d, 0.02, 0.5, 164, 300, 8.0, 0.05, 0.2, waveSquare, 1.2)
				addNoise(d, 0, 0.5, 0.18, 0x9999, 0.8, 0.18, false)
			}, 0.78)
		}()},
		{ID: "shared/audio/audio/enemy_garg_windup", Group: "enemy", Name: "garg windup", Samples: func() []float32 {
			return build(0.56, func(d []float32) {
				addVibrato(d, 0, 0.55, 72, 190, 11, 0.08, 0.48, waveSaw, 0.45)
				addVibrato(d, 0, 0.55, 144, 380, 11, 0.05, 0.2, waveSquare, 0.7)
				addNoise(d, 0, 0.5, 0.2, 0xaaaa, 0.4, 0.2, false)
			}, 0.82)
		}()},
		{ID: "shared/audio/audio/enemy_garg_charge", Group: "enemy", Name: "garg charge", Samples: func() []float32 {
			return build(0.9, func(d []float32) {
				addVibrato(d, 0, 0.85, 155, 80, 14, 0.10, 0.45, waveSaw, 0.65)
				addVibrato(d, 0, 0.8, 78, 45, 7, 0.08, 0.3, waveSquare, 0.8)
				addNoise(d, 0.02, 0.8, 0.32, 0xbbbb, 0.7, 0.35, false)
				addNoise(d, 0.0, 0.2, 0.2, 0xcccc, 1.5, 0.7, true)
			}, 0.86)
		}()},
		{ID: "shared/audio/audio/enemy_garg_bite", Group: "enemy", Name: "garg bite", Samples: func() []float32 {
			return build(0.25, func(d []float32) {
				addThump(d, 0, 0.22, 150, 55, 0.65)
				addNoise(d, 0, 0.07, 0.42, 0xdddd, 2.4, 0.75, true)
				addTone(d, 0, 0.14, 240, 100, 0.25, waveSaw, 1.5)
			}, 0.85)
		}()},
		{ID: "shared/audio/audio/enemy_garg_hurt", Group: "enemy", Name: "garg hurt", Samples: func() []float32 {
			return build(0.3, func(d []float32) {
				addVibrato(d, 0, 0.28, 185, 105, 18, 0.07, 0.48, waveSaw, 1.3)
				addNoise(d, 0, 0.14, 0.22, 0xeeee, 1.8, 0.25, false)
			}, 0.74)
		}()},
		{ID: "shared/audio/audio/enemy_garg_die", Group: "enemy", Name: "garg die", Samples: func() []float32 {
			return build(1.15, func(d []float32) {
				addVibrato(d, 0, 0.9, 175, 42, 9, 0.10, 0.42, waveSaw, 0.75)
				addVibrato(d, 0, 0.8, 88, 34, 5, 0.08, 0.25, waveSquare, 1.0)
				addNoise(d, 0.25, 0.75, 0.3, 0xf00d, 1.0, 0.2, false)
				addThump(d, 0.72, 0.35, 85, 32, 0.55)
				addNoise(d, 0.74, 0.05, 0.35, 0xbeef, 2.0, 0.9, true)
			}, 0.84)
		}()},
		// Keen.
		{ID: "shared/audio/audio/character_keen_hurt", Group: "character", Name: "keen hurt", Samples: func() []float32 {
			return build(0.22, func(d []float32) {
				addTone(d, 0, 0.18, 390, 250, 0.4, waveTriangle, 1.5)
				addTone(d, 0, 0.14, 780, 500, 0.15, waveSine, 2.0)
				addNoise(d, 0, 0.05, 0.2, 0x1234, 2.0, 0.5, false)
			}, 0.62)
		}()},
		{ID: "shared/audio/audio/character_keen_die", Group: "character", Name: "keen die", Samples: func() []float32 {
			return build(0.85, func(d []float32) {
				addTone(d, 0, 0.7, 430, 75, 0.42, waveTriangle, 0.9)
				addTone(d, 0.05, 0.6, 215, 45, 0.2, waveSaw, 1.2)
				addNoise(d, 0.35, 0.3, 0.25, 0x4321, 1.5, 0.3, false)
				addThump(d, 0.58, 0.25, 90, 40, 0.45)
			}, 0.72)
		}()},
		{ID: "shared/audio/audio/character_keen_respawn", Group: "character", Name: "keen respawn", Samples: func() []float32 {
			return build(0.5, func(d []float32) {
				addTone(d, 0, 0.45, 320, 980, 0.4, waveSine, 0.8)
				addTone(d, 0.03, 0.42, 640, 1960, 0.18, waveTriangle, 1.0)
				addNoise(d, 0, 0.4, 0.08, 0x8765, 1.0, 0.3, false)
			}, 0.58)
		}()},
		{ID: "shared/audio/audio/effect_spawn", Group: "effect", Name: "spawn shimmer", Samples: func() []float32 {
			return build(0.36, func(d []float32) {
				addTone(d, 0, 0.32, 520, 1300, 0.35, waveSine, 1.0)
				addTone(d, 0.02, 0.3, 780, 1750, 0.15, waveTriangle, 1.2)
			}, 0.5)
		}()},
		// UI / flow.
		{ID: "shared/audio/audio/effect_hitmarker", Group: "effect", Name: "hit marker tick", Samples: func() []float32 {
			return build(0.055, func(d []float32) {
				addTone(d, 0, 0.045, 1550, 1300, 0.3, waveSine, 2.0)
				addTone(d, 0, 0.035, 3100, 2600, 0.1, waveTriangle, 2.5)
			}, 0.35)
		}()},
		{ID: "shared/audio/audio/ui_hover", Group: "ui", Name: "ui hover", Samples: func() []float32 {
			return build(0.06, func(d []float32) {
				addTone(d, 0, 0.05, 1050, 1250, 0.25, waveSine, 1.5)
			}, 0.3)
		}()},
		{ID: "shared/audio/audio/ui_click", Group: "ui", Name: "ui click", Samples: func() []float32 {
			return build(0.09, func(d []float32) {
				addTone(d, 0, 0.07, 760, 1150, 0.3, waveTriangle, 1.8)
				addNoise(d, 0, 0.01, 0.25, 0x1, 2, 1.0, true)
			}, 0.45)
		}()},
		{ID: "shared/audio/audio/ui_back", Group: "ui", Name: "ui back", Samples: func() []float32 {
			return build(0.1, func(d []float32) {
				addTone(d, 0, 0.09, 620, 380, 0.3, waveTriangle, 1.8)
			}, 0.4)
		}()},
		{ID: "shared/audio/audio/ui_lobby_join", Group: "ui", Name: "lobby join", Samples: func() []float32 {
			return build(0.3, func(d []float32) {
				addTone(d, 0, 0.15, 660, 660, 0.35, waveSine, 1.2)
				addTone(d, 0.11, 0.17, 990, 990, 0.35, waveSine, 1.2)
			}, 0.5)
		}()},
		{ID: "shared/audio/audio/ui_lobby_leave", Group: "ui", Name: "lobby leave", Samples: func() []float32 {
			return build(0.28, func(d []float32) {
				addTone(d, 0, 0.14, 880, 880, 0.32, waveSine, 1.2)
				addTone(d, 0.1, 0.16, 587, 587, 0.32, waveSine, 1.2)
			}, 0.46)
		}()},
		{ID: "shared/audio/audio/ui_match_win", Group: "ui", Name: "match win", Samples: func() []float32 {
			return build(0.9, func(d []float32) {
				for i, f := range []float64{523.25, 659.25, 783.99, 1046.5} {
					addTone(d, 0.13*float64(i), 0.28, f, f, 0.34, waveTriangle, 1.0)
					addTone(d, 0.13*float64(i), 0.28, f*2, f*2, 0.1, waveSine, 1.4)
				}
			}, 0.55)
		}()},
		{ID: "shared/audio/audio/ui_match_lose", Group: "ui", Name: "match lose", Samples: func() []float32 {
			return build(0.85, func(d []float32) {
				for i, f := range []float64{440, 349.23, 293.66, 220} {
					addTone(d, 0.17*float64(i), 0.3, f, f, 0.32, waveTriangle, 1.0)
				}
			}, 0.5)
		}()},
	}
	// Arena ambience: 8 second seamless loop.
	amb := make([]float32, int(8.6*SampleRate))
	for i := range amb {
		t := float64(i) / SampleRate
		lfo := 0.75 + 0.25*math.Sin(2*math.Pi*0.125*t)
		amb[i] += float32(0.16 * lfo * math.Sin(2*math.Pi*55*t))
		amb[i] += float32(0.10 * lfo * math.Sin(2*math.Pi*82.5*t+0.7))
		amb[i] += float32(0.05 * math.Sin(2*math.Pi*110*t+1.3))
	}
	addNoise(amb, 0, 8.6, 0.09, 0x51f00d, 0.0, 0.03, false)
	// Low-frequency periodic hum modulation.
	for i := range amb {
		t := float64(i) / SampleRate
		amb[i] *= float32(0.88 + 0.12*math.Sin(2*math.Pi*0.25*t))
	}
	loop := crossfadeLoop(amb, 8.0, 0.5)
	normalize(loop, 0.5)
	defs = append(defs, Definition{ID: "shared/audio/audio/ambience_arena", Group: "ambience", Name: "arena ambience loop", Samples: loop})
	return defs
}

func AddToPack(p *assets.Pack) error {
	if p == nil {
		return fmt.Errorf("nil pack")
	}
	for _, def := range Clips() {
		p.Audio[def.ID] = assets.AudioClip{
			ID: def.ID, Name: def.Name, Channels: 1, Rate: SampleRate, PCM: toPCM(def.Samples),
		}
	}
	return nil
}

func audioPathParts(def Definition) (group, name string) {
	last := string(def.ID)
	if i := strings.LastIndex(last, "/"); i >= 0 {
		last = last[i+1:]
	}
	group = def.Group
	name = strings.TrimPrefix(last, group+"_")
	return group, name
}

func audioSourceRelativePath(group, name string) string {
	switch group {
	case "character":
		return "characters/keen/" + name + ".wav"
	case "enemy":
		switch {
		case strings.HasPrefix(name, "yorp_"):
			return "enemies/yorp/" + name + ".wav"
		case strings.HasPrefix(name, "garg_"):
			return "enemies/garg/" + name + ".wav"
		}
		return "enemies/" + name + ".wav"
	case "weapon":
		return "items/gun/" + name + ".wav"
	default:
		return "audio/" + group + "/" + name + ".wav"
	}
}

// SourceAssets lists the WAV source files written by WriteSources.
func SourceAssets() []assets.SourceAsset {
	defs := Clips()
	out := make([]assets.SourceAsset, 0, len(defs))
	for _, def := range defs {
		group, name := audioPathParts(def)
		out = append(out, assets.SourceAsset{
			ID:       string(def.ID),
			Kind:     "audio",
			Style:    "shared",
			Category: "audio",
			Group:    group,
			Path:     audioSourceRelativePath(group, name),
		})
	}
	return out
}

// WriteSources writes auditionable 16-bit mono WAV files for every clip under
// the common asset root directory, colocated with the matching asset group.
func WriteSources(styleRoot string) ([]assets.SourceAsset, error) {
	for _, def := range Clips() {
		group, name := audioPathParts(def)
		rel := audioSourceRelativePath(group, name)
		path := filepath.Join(styleRoot, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return nil, err
		}
		pcm := toPCM(def.Samples)
		if err := os.WriteFile(path, wavFile(pcm, SampleRate, 1), 0o644); err != nil {
			return nil, err
		}
	}
	return SourceAssets(), nil
}

func wavFile(pcm []byte, rate uint32, channels uint16) []byte {
	const headerSize = 44
	out := make([]byte, headerSize+len(pcm))
	copy(out[0:4], "RIFF")
	binary.LittleEndian.PutUint32(out[4:8], uint32(len(out)-8))
	copy(out[8:12], "WAVE")
	copy(out[12:16], "fmt ")
	binary.LittleEndian.PutUint32(out[16:20], 16)
	binary.LittleEndian.PutUint16(out[20:22], 1) // PCM
	binary.LittleEndian.PutUint16(out[22:24], channels)
	binary.LittleEndian.PutUint32(out[24:28], rate)
	binary.LittleEndian.PutUint32(out[28:32], rate*uint32(channels)*2)
	binary.LittleEndian.PutUint16(out[32:34], channels*2)
	binary.LittleEndian.PutUint16(out[34:36], 16)
	copy(out[36:40], "data")
	binary.LittleEndian.PutUint32(out[40:44], uint32(len(pcm)))
	copy(out[44:], pcm)
	return out
}
