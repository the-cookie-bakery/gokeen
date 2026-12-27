package sfx

func xorshift(seed *uint64) float64 {

	x := *seed
	x ^= x << 13
	x ^= x >> 7
	x ^= x << 17
	*seed = x
	return float64(x>>11)/float64(1<<53)*2 - 1

}
