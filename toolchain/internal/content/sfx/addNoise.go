package sfx

import "math"

// addNoise layers filtered noise. lpAlpha is the one-pole smoothing amount
// (1 = raw white noise, smaller = darker). highpass removes the slow component.
func addNoise(dst []float32, start, dur, amp float64, seed uint64, decay_pow, lp_alpha float64, is_highpass bool) {

	start_idx := int(start * SampleRate)
	n := int(dur * SampleRate)
	if n <= 0 || start_idx >= len(dst) {
		return
	}
	lp := 0.0
	for i := 0; i < n && start_idx+i < len(dst); i++ {

		t := float64(i) / float64(n)
		nz := xorshift(&seed)
		lp += lp_alpha * (nz - lp)
		v := lp
		if is_highpass == true {
			v = nz - lp
		}
		env := math.Pow(1-t, decay_pow)
		dst[start_idx+i] += float32(v * amp * env)

	}

}
