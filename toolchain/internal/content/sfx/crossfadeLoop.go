package sfx

// crossfadeLoop turns a longer buffer into a seamless one-shot loop by
// crossfading its tail into its head.
func crossfadeLoop(src []float32, loop_seconds, fade_seconds float32) []float32 {

	loop_n := int(loop_seconds * SampleRate)
	fade_n := int(fade_seconds * SampleRate)
	if loop_n <= fade_n || len(src) < loop_n+fade_n {

		out := make([]float32, len(src))
		copy(out, src)
		return out

	}
	out := make([]float32, loop_n)
	copy(out, src[:loop_n])
	for i := 0; i < fade_n; i++ {

		t := float32(i) / float32(fade_n)
		out[i] = out[i]*t + src[loop_n+i]*(1-t)

	}
	return out

}
