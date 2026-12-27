package sfx

import (
	"math"
)

const SampleRate = 48000

type waveKind uint8

const (
	waveSine waveKind = iota
	waveSquare
	waveSaw
	waveTriangle
)

func oscillator(kind waveKind, phase float64) float64 {
	frac := phase - math.Floor(phase)
	switch kind {
	case waveSine:
		return math.Sin(2 * math.Pi * frac)
	case waveSquare:
		if frac < 0.5 {
			return 1
		}
		return -1
	case waveSaw:
		return 2*frac - 1
	case waveTriangle:
		if frac < 0.5 {
			return 4*frac - 1
		}
		return 3 - 4*frac
	default:
		return 0
	}
}

func newBuffer(seconds float32) []float32 {
	n := int(math.Round(float64(seconds) * SampleRate))
	if n < 1 {
		n = 1
	}
	return make([]float32, n)
}

// addTone layers an exponentially pitch-swept oscillator with a short attack
// and decay envelope onto dst.
func addTone(dst []float32, start, dur, f0, f1, amp float64, kind waveKind, decayPow float64) {
	startIdx := int(start * SampleRate)
	n := int(dur * SampleRate)
	if n <= 0 || startIdx >= len(dst) {
		return
	}
	phase := 0.0
	attack := 0.004
	if dur < 0.04 {
		attack = dur * 0.2
	}
	for i := 0; i < n && startIdx+i < len(dst); i++ {
		t := float64(i) / float64(n)
		f := f0
		if f0 > 0 && f1 > 0 && f0 != f1 {
			f = f0 * math.Pow(f1/f0, t)
		} else if f1 > 0 {
			f = f1
		}
		phase += f / SampleRate
		env := math.Pow(1-t, decayPow)
		if i < int(attack*SampleRate) {
			env *= float64(i) / (attack * SampleRate)
		}
		dst[startIdx+i] += float32(oscillator(kind, phase) * amp * env)
	}
}

// addVibrato layers a pitched oscillator with frequency modulation.
func addVibrato(dst []float32, start, dur, f0, f1, vibHz, vibDepth, amp float64, kind waveKind, decayPow float64) {
	startIdx := int(start * SampleRate)
	n := int(dur * SampleRate)
	if n <= 0 || startIdx >= len(dst) {
		return
	}
	phase := 0.0
	attack := 0.006
	for i := 0; i < n && startIdx+i < len(dst); i++ {
		t := float64(i) / float64(n)
		sec := float64(i) / SampleRate
		f := f0 * math.Pow(f1/f0, t)
		f *= 1 + vibDepth*math.Sin(2*math.Pi*vibHz*sec)
		phase += f / SampleRate
		env := math.Pow(1-t, decayPow)
		if i < int(attack*SampleRate) {
			env *= float64(i) / (attack * SampleRate)
		}
		dst[startIdx+i] += float32(oscillator(kind, phase) * amp * env)
	}
}

func xorshift(seed *uint64) float64 {
	x := *seed
	x ^= x << 13
	x ^= x >> 7
	x ^= x << 17
	*seed = x
	return float64(x>>11)/float64(1<<53)*2 - 1
}

// addNoise layers filtered noise. lpAlpha is the one-pole smoothing amount
// (1 = raw white noise, smaller = darker). highpass removes the slow component.
func addNoise(dst []float32, start, dur, amp float64, seed uint64, decayPow, lpAlpha float64, highpass bool) {
	startIdx := int(start * SampleRate)
	n := int(dur * SampleRate)
	if n <= 0 || startIdx >= len(dst) {
		return
	}
	lp := 0.0
	for i := 0; i < n && startIdx+i < len(dst); i++ {
		t := float64(i) / float64(n)
		nz := xorshift(&seed)
		lp += lpAlpha * (nz - lp)
		v := lp
		if highpass {
			v = nz - lp
		}
		env := math.Pow(1-t, decayPow)
		dst[startIdx+i] += float32(v * amp * env)
	}
}

func addThump(dst []float32, start, dur, f0, f1, amp float64) {
	addTone(dst, start, dur, f0, f1, amp, waveSine, 2.2)
}

func normalize(dst []float32, target float32) {
	peak := float32(0)
	for _, v := range dst {
		a := v
		if a < 0 {
			a = -a
		}
		if a > peak {
			peak = a
		}
	}
	if peak < 1e-6 {
		return
	}
	gain := target / peak
	for i := range dst {
		dst[i] *= gain
	}
}

func fadeEdges(dst []float32, seconds float32) {
	n := int(seconds * SampleRate)
	if n < 1 {
		return
	}
	if n*2 > len(dst) {
		n = len(dst) / 2
	}
	for i := 0; i < n; i++ {
		g := float32(i) / float32(n)
		dst[i] *= g
		dst[len(dst)-1-i] *= g
	}
}

// crossfadeLoop turns a longer buffer into a seamless one-shot loop by
// crossfading its tail into its head.
func crossfadeLoop(src []float32, loopSeconds, fadeSeconds float32) []float32 {
	loopN := int(loopSeconds * SampleRate)
	fadeN := int(fadeSeconds * SampleRate)
	if loopN <= fadeN || len(src) < loopN+fadeN {
		out := make([]float32, len(src))
		copy(out, src)
		return out
	}
	out := make([]float32, loopN)
	copy(out, src[:loopN])
	for i := 0; i < fadeN; i++ {
		t := float32(i) / float32(fadeN)
		out[i] = out[i]*t + src[loopN+i]*(1-t)
	}
	return out
}

func toPCM(dst []float32) []byte {
	pcm := make([]byte, len(dst)*2)
	for i, v := range dst {
		if v > 1 {
			v = 1
		}
		if v < -1 {
			v = -1
		}
		s := int16(math.Round(float64(v) * 32767))
		pcm[i*2] = byte(s)
		pcm[i*2+1] = byte(uint16(s) >> 8)
	}
	return pcm
}

func build(seconds float32, layers func(dst []float32), peak float32) []float32 {
	dst := newBuffer(seconds)
	layers(dst)
	normalize(dst, peak)
	fadeEdges(dst, 0.003)
	return dst
}
