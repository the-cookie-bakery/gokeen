package audio

import (
	"encoding/binary"
	"math"
	"testing"

	"gokeen/assets"
	maths "gokeen/engine/mathematics"
)

func testClip(seconds float32, freq float64) assets.AudioClip {
	n := int(seconds * MixRate)
	pcm := make([]byte, n*2)
	for i := 0; i < n; i++ {
		v := int16(math.Sin(2*math.Pi*freq*float64(i)/MixRate) * 14000)
		binary.LittleEndian.PutUint16(pcm[i*2:], uint16(v))
	}
	return assets.AudioClip{ID: "test", Name: "test", Channels: 1, Rate: MixRate, PCM: pcm}
}

func channelRMS(buf []byte) (float64, float64) {
	var sumL, sumR float64
	frames := len(buf) / 4
	for i := 0; i < frames; i++ {
		l := float64(int16(binary.LittleEndian.Uint16(buf[i*4:]))) / 32768
		r := float64(int16(binary.LittleEndian.Uint16(buf[i*4+2:]))) / 32768
		sumL += l * l
		sumR += r * r
	}
	if frames == 0 {
		return 0, 0
	}
	return math.Sqrt(sumL / float64(frames)), math.Sqrt(sumR / float64(frames))
}

func TestMixerPlaysAndClamps(t *testing.T) {
	clips := map[assets.AudioClipID]assets.AudioClip{"tone": testClip(0.2, 440)}
	m := NewMixer(clips, nil)
	if !m.Play("tone", Params{Volume: 1}) {
		t.Fatal("play failed")
	}
	pcm := m.MixPCM(2400)
	l, r := channelRMS(pcm)
	if l < 0.1 || r < 0.1 {
		t.Fatalf("expected audible output, rms L=%v R=%v", l, r)
	}
	// Master mute must silence the next chunk.
	m.SetVolumes(0, 1, 1, 1)
	pcm = m.MixPCM(2400)
	l, r = channelRMS(pcm)
	if l > 1e-4 || r > 1e-4 {
		t.Fatalf("master mute did not silence output: L=%v R=%v", l, r)
	}
}

func TestMixerSpatialPanningAndAttenuation(t *testing.T) {
	clips := map[assets.AudioClipID]assets.AudioClip{"tone": testClip(0.3, 500)}
	m := NewMixer(clips, nil)
	m.SetListener(maths.V3(0, 0, 0), maths.V3(0, 0, -1)) // right is +X
	m.Play("tone", Params{Volume: 1, Spatial: true, Position: maths.V3(12, 0, 0), MaxDistance: 40})
	pcm := m.MixPCM(2000)
	left, right := channelRMS(pcm)
	if right <= left*1.5 {
		t.Fatalf("expected right-panned sound: L=%v R=%v", left, right)
	}
	// A sound beyond max distance is not started.
	if m.Play("tone", Params{Volume: 1, Spatial: true, Position: maths.V3(0, 0, -100), MaxDistance: 20}) {
		t.Fatal("sound beyond max distance was started")
	}
}

func TestMixerVoiceCapAndCoalescing(t *testing.T) {
	clips := map[assets.AudioClipID]assets.AudioClip{"tone": testClip(0.5, 300)}
	m := NewMixer(clips, nil)
	for i := 0; i < 80; i++ {
		m.Play("tone", Params{Volume: 0.1, Priority: i % 5})
	}
	if len(m.voices) > MaxVoices {
		t.Fatalf("voice cap exceeded: %d", len(m.voices))
	}
	// Let all voices finish before testing tag coalescing.
	m.MixPCM(MixRate)
	if len(m.voices) != 0 {
		t.Fatalf("voices did not finish: %d", len(m.voices))
	}
	if !m.Play("tone", Params{Volume: 1, Tag: "growl"}) {
		t.Fatal("first tagged voice rejected")
	}
	if m.Play("tone", Params{Volume: 1, Tag: "growl"}) {
		t.Fatal("duplicate active tag was accepted")
	}
	m.StopTag("growl")
	for _, v := range m.voices {
		if v.tag == "growl" {
			t.Fatal("StopTag left tagged voice active")
		}
	}
}
