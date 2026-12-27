package sfx

import "math"

// addVibrato layers a pitched oscillator with frequency modulation.
func addVibrato(dst []float32, start, dur, f0, f1, vib_hz, vib_depth, amp float64, kind waveKind, decay_pow float64) {

	start_idx := int(start * SampleRate)
	n := int(dur * SampleRate)
	if n <= 0 || start_idx >= len(dst) {
		return
	}
	phase := 0.0
	attack := 0.006
	for i := 0; i < n && start_idx+i < len(dst); i++ {

		t := float64(i) / float64(n)
		sec := float64(i) / SampleRate
		f := f0 * math.Pow(f1/f0, t)
		f *= 1 + vib_depth*math.Sin(2*math.Pi*vib_hz*sec)
		phase += f / SampleRate
		env := math.Pow(1-t, decay_pow)
		if i < int(attack*SampleRate) {
			env *= float64(i) / (attack * SampleRate)
		}
		dst[start_idx+i] += float32(oscillator(kind, phase) * amp * env)

	}

}
