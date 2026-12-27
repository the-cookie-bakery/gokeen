package sfx

func addThump(dst []float32, start, dur, f0, f1, amp float64) {
	addTone(dst, start, dur, f0, f1, amp, waveSine, 2.2)
}
