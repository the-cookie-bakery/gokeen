package fx

func hash2(x, y int, seed uint32) float64 {

	h := uint32(x)*374761393 + uint32(y)*668265263 + seed*2147483647
	h = (h ^ (h >> 13)) * 1274126177
	h ^= h >> 16
	return float64(h&0xffffff) / float64(0xffffff)

}
