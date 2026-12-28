package arena

// shimmerFadeAlpha is a smoothstep from fully transparent (0) at the start of
// the preview to fully visible (1) at its end.
func shimmerFadeAlpha(progress float32) float32 {

	if progress > 0 {

		if progress < 1 {
			return progress * progress * (3 - 2*progress)
		} else {
			return 1

		}
	} else {
		return 0
	}

}
