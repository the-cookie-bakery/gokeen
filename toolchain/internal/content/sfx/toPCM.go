package sfx

import "math"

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
