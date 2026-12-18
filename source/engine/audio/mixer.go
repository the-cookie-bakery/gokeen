// Package audio implements a small software mixer and spatial sound playback
// on top of a queued SDL audio output. It has no dependency on the renderer or
// simulation; callers submit clip IDs and positions.
package audio

import (
	"encoding/binary"
	"math"
	"sync"
	"time"

	"gokeen/assets"
	maths "gokeen/engine/mathematics"
)

const (
	MixRate     = 48000
	MaxVoices   = 32
	chunkFrames = 480 // 10 ms
)

// Output is the minimal queued PCM sink, implemented by sdl2.AudioDevice.
type Output interface {
	Queue(pcm []byte) error
	QueuedBytes() int
	Clear()
	Pause(bool)
	Close() error
}

type Bus uint8

const (
	BusSFX Bus = iota
	BusUI
	BusAmbience
)

type Params struct {
	Volume      float32
	Pitch       float32
	Pan         float32
	Loop        bool
	Priority    int
	Bus         Bus
	Spatial     bool
	Position    maths.Vec3
	MaxDistance float32
	Tag         string
	MinInterval float32
}

type clipData struct {
	samples  []float32
	frames   int
	channels int
	rate     float64
}

type voice struct {
	id       uint64
	clip     *clipData
	cursor   float64
	step     float64
	gain     float32
	pan      float32
	loop     bool
	priority int
	bus      Bus
	tag      string
}

type Mixer struct {
	mu       sync.Mutex
	clips    map[assets.AudioClipID]*clipData
	voices   []voice
	nextID   uint64
	now      float32
	lastPlay map[string]float32

	masterVol   float32
	sfxVol      float32
	uiVol       float32
	ambienceVol float32

	listenerPos   maths.Vec3
	listenerRight maths.Vec3
	hasListener   bool

	out        Output
	stop       chan struct{}
	done       chan struct{}
	started    bool
	closeOnce  sync.Once
	bufBytes   []byte
	mixL, mixR []float32
	running    bool
}

func NewMixer(clips map[assets.AudioClipID]assets.AudioClip, out Output) *Mixer {
	m := &Mixer{
		clips:       make(map[assets.AudioClipID]*clipData, len(clips)),
		lastPlay:    make(map[string]float32),
		masterVol:   1,
		sfxVol:      1,
		uiVol:       0.8,
		ambienceVol: 0.65,
		out:         out,
		stop:        make(chan struct{}),
		done:        make(chan struct{}),
		bufBytes:    make([]byte, chunkFrames*4),
		mixL:        make([]float32, chunkFrames),
		mixR:        make([]float32, chunkFrames),
	}
	for id, c := range clips {
		if c.Channels == 0 || c.Rate == 0 || len(c.PCM) < int(c.Channels)*2 {
			continue
		}
		channels := int(c.Channels)
		if channels > 2 {
			channels = 2
		}
		count := len(c.PCM) / 2
		frames := count / channels
		if frames == 0 {
			continue
		}
		samples := make([]float32, frames*channels)
		for i := 0; i < len(samples); i++ {
			v := int16(binary.LittleEndian.Uint16(c.PCM[i*2:]))
			samples[i] = float32(v) / 32768
		}
		m.clips[id] = &clipData{samples: samples, frames: frames, channels: channels, rate: float64(c.Rate)}
	}
	return m
}

// Start launches the background mixing loop. If out is nil the mixer remains
// usable for offline tests and silently ignores playback.
func (m *Mixer) Start() {
	if m == nil || m.out == nil || m.running {
		return
	}
	m.running = true
	go m.loop()
}

func (m *Mixer) loop() {
	defer close(m.done)
	chunkBytes := chunkFrames * 4
	target := chunkBytes * 5 // ~50 ms queued
	for {
		select {
		case <-m.stop:
			return
		default:
		}
		queued := m.out.QueuedBytes()
		for queued < target {
			m.mixBytes(m.bufBytes, chunkFrames)
			if err := m.out.Queue(m.bufBytes); err != nil {
				return
			}
			queued = m.out.QueuedBytes()
			select {
			case <-m.stop:
				return
			default:
			}
		}
		time.Sleep(4 * time.Millisecond)
	}
}

func (m *Mixer) Close() {
	if m == nil {
		return
	}
	m.closeOnce.Do(func() {
		if m.out != nil {
			close(m.stop)
			if m.running {
				<-m.done
			}
			m.out.Clear()
			_ = m.out.Close()
		}
	})
}

func (m *Mixer) SetVolumes(master, sfx, ui, ambience float32) {
	if m == nil {
		return
	}
	m.mu.Lock()
	m.masterVol = clamp01(master)
	m.sfxVol = clamp01(sfx)
	m.uiVol = clamp01(ui)
	m.ambienceVol = clamp01(ambience)
	m.mu.Unlock()
}

// SetListener updates the spatial listener. forward may have any pitch; only
// its horizontal direction is used for panning.
func (m *Mixer) SetListener(position, forward maths.Vec3) {
	if m == nil {
		return
	}
	f := maths.V3(forward.X, 0, forward.Z)
	if f.LengthSquared() < 1e-8 {
		return
	}
	f = f.Normalize()
	right := f.Cross(maths.V3(0, 1, 0))
	if right.LengthSquared() < 1e-8 {
		return
	}
	right = right.Normalize()
	m.mu.Lock()
	m.listenerPos = position
	m.listenerRight = right
	m.hasListener = true
	m.mu.Unlock()
}

func (m *Mixer) Play(id assets.AudioClipID, p Params) bool {
	if m == nil {
		return false
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	clip := m.clips[id]
	if clip == nil {
		return false
	}
	if p.Tag != "" && p.MinInterval > 0 {
		if last, ok := m.lastPlay[p.Tag]; ok && m.now-last < p.MinInterval {
			return false
		}
	}
	volume := p.Volume
	if volume <= 0 {
		volume = 1
	}
	if volume > 4 {
		volume = 4
	}
	pan := p.Pan
	gain := volume
	if p.Spatial && m.hasListener {
		dist := p.Position.Distance(m.listenerPos)
		maxDist := p.MaxDistance
		if maxDist <= 0 {
			maxDist = 45
		}
		falloff := 1 - dist/maxDist
		if falloff <= 0 {
			return false
		}
		falloff *= falloff
		gain *= falloff
		d := p.Position.Sub(m.listenerPos)
		if dist > 0.05 {
			side := d.Dot(m.listenerRight) / dist
			pan += side * 0.8
		}
	}
	if pan < -1 {
		pan = -1
	}
	if pan > 1 {
		pan = 1
	}
	if p.Tag != "" {
		for i := range m.voices {
			if m.voices[i].tag == p.Tag {
				return false
			}
		}
	}
	if len(m.voices) >= MaxVoices {
		// Steal the lowest-priority, oldest voice.
		worst := 0
		for i := 1; i < len(m.voices); i++ {
			if m.voices[i].priority < m.voices[worst].priority ||
				(m.voices[i].priority == m.voices[worst].priority && m.voices[i].id < m.voices[worst].id) {
				worst = i
			}
		}
		if p.Priority < m.voices[worst].priority {
			return false
		}
		m.voices[worst] = m.voices[len(m.voices)-1]
		m.voices = m.voices[:len(m.voices)-1]
	}
	pitch := p.Pitch
	if pitch <= 0 {
		pitch = 1
	}
	m.nextID++
	v := voice{
		id: m.nextID, clip: clip, cursor: 0,
		step: clip.rate / MixRate * float64(pitch),
		gain: gain, pan: pan, loop: p.Loop, priority: p.Priority, bus: p.Bus, tag: p.Tag,
	}
	m.voices = append(m.voices, v)
	if p.Tag != "" {
		m.lastPlay[p.Tag] = m.now
	}
	return true
}

// StopTag removes all active voices carrying the given loop/tag identifier.
func (m *Mixer) StopTag(tag string) {
	if m == nil || tag == "" {
		return
	}
	m.mu.Lock()
	kept := m.voices[:0]
	for _, v := range m.voices {
		if v.tag != tag {
			kept = append(kept, v)
		}
	}
	m.voices = kept
	delete(m.lastPlay, tag)
	m.mu.Unlock()
}

// PlayUI is a convenience wrapper for non-spatial menu sounds.
func (m *Mixer) PlayUI(id assets.AudioClipID, volume float32) bool {
	return m.Play(id, Params{Volume: volume, Bus: BusUI, Priority: 20})
}

// MixPCM renders a number of stereo frames (for tests and offline checks)
// without touching the audio output.
func (m *Mixer) MixPCM(frames int) []byte {
	if m == nil || frames <= 0 {
		return nil
	}
	buf := make([]byte, frames*4)
	var left, right []float32
	m.mu.Lock()
	if cap(m.mixL) < frames {
		m.mixL = make([]float32, frames)
		m.mixR = make([]float32, frames)
	}
	left = m.mixL[:frames]
	right = m.mixR[:frames]
	m.mu.Unlock()
	m.mixAndEncode(left, right, buf, frames)
	return buf
}

func (m *Mixer) mixBytes(buf []byte, frames int) {
	m.mu.Lock()
	left := m.mixL[:frames]
	right := m.mixR[:frames]
	m.mu.Unlock()
	m.mixAndEncode(left, right, buf, frames)
}

func (m *Mixer) mixAndEncode(left, right []float32, buf []byte, frames int) {
	for i := range left {
		left[i] = 0
		right[i] = 0
	}
	m.mu.Lock()
	active := m.voices[:0]
	for vi := range m.voices {
		v := &m.voices[vi]
		clip := v.clip
		// Equal-power-ish pan: centre is 0.707 per channel to keep power
		// constant, then a modest headroom factor.
		panL := float32(math.Cos((float64(v.pan) + 1) * math.Pi * 0.25))
		panR := float32(math.Sin((float64(v.pan) + 1) * math.Pi * 0.25))
		busVol := m.sfxVol
		switch v.bus {
		case BusUI:
			busVol = m.uiVol
		case BusAmbience:
			busVol = m.ambienceVol
		}
		gainL := v.gain * panL * busVol
		gainR := v.gain * panR * busVol
		finished := false
		for i := 0; i < frames; i++ {
			if v.cursor >= float64(clip.frames) {
				if v.loop {
					v.cursor = math.Mod(v.cursor, float64(clip.frames))
				} else {
					finished = true
					break
				}
			}
			idx := int(v.cursor)
			next := idx + 1
			if next >= clip.frames {
				if v.loop {
					next = 0
				} else {
					next = idx
				}
			}
			frac := float32(v.cursor - float64(idx))
			var sl, sr float32
			if clip.channels == 1 {
				a := clip.samples[idx]
				b := clip.samples[next]
				sl = a + (b-a)*frac
				sr = sl
			} else {
				a0, a1 := clip.samples[idx*2], clip.samples[idx*2+1]
				b0, b1 := clip.samples[next*2], clip.samples[next*2+1]
				sl = a0 + (b0-a0)*frac
				sr = a1 + (b1-a1)*frac
			}
			left[i] += sl * gainL
			right[i] += sr * gainR
			v.cursor += v.step
		}
		if !finished {
			active = append(active, *v)
		}
	}
	m.voices = active
	master := m.masterVol
	m.now += float32(frames) / MixRate
	// Clean old coalescing timestamps occasionally.
	if len(m.lastPlay) > 128 {
		for k, t := range m.lastPlay {
			if m.now-t > 10 {
				delete(m.lastPlay, k)
			}
		}
	}
	m.mu.Unlock()

	for i := 0; i < frames; i++ {
		l, r := left[i], right[i]
		l = l * master
		r = r * master
		l = softClip(l)
		r = softClip(r)
		li := int16(math.Round(float64(clampUnit(l)) * 32767))
		ri := int16(math.Round(float64(clampUnit(r)) * 32767))
		binary.LittleEndian.PutUint16(buf[i*4:], uint16(li))
		binary.LittleEndian.PutUint16(buf[i*4+2:], uint16(ri))
	}
}

func softClip(v float32) float32 {
	// Gentle saturation keeps loud overlapping effects from clipping harshly.
	return float32(math.Tanh(float64(v * 1.15)))
}

func clampUnit(v float32) float32 {
	if v > 1 {
		return 1
	}
	if v < -1 {
		return -1
	}
	return v
}

func clamp01(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}
