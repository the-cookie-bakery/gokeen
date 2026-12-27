package arena

func arcUnit(x uint64) float32 {
	return float32((x>>40)&0xffffff) / float32(1<<24)
}
