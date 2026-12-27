package sfx

import "math"

// addTone layers an exponentially pitch-swept oscillator with a short attack
// and decay envelope onto dst.
func addTone(dst []float32, start, dur, f0, f1, amp float64, kind waveKind, decay_pow float64) {

	start_idx := int(start * SampleRate)
	n := int(dur * SampleRate)
	if n <= 0 || start_idx >= len(dst) {
		return
	}
	phase := 0.0
	attack := 0.004
	if dur < 0.04 {
		attack = dur * 0.2
	}
	for i := 0; i < n && start_idx+i < len(dst); i++ {

		t := float64(i) / float64(n)
		f := f0
		if f0 > 0 && f1 > 0 && f0 != f1 {
			f = f0 * math.Pow(f1/f0, t)
		} else if f1 > 0 {
			f = f1
		}
		phase += f / SampleRate
		env := math.Pow(1-t, decay_pow)
		if i < int(attack*SampleRate) {
			env *= float64(i) / (attack * SampleRate)
		}
		dst[start_idx+i] += float32(oscillator(kind, phase) * amp * env)

	}

}
