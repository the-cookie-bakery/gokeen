package levels

func lowerASCII(value string) string {

	out := make([]byte, len(value))
	for i := 0; i < len(value); i++ {

		c := value[i]
		if c >= 'A' && c <= 'Z' {

			c += 'a' - 'A'

		}
		out[i] = c

	}
	return string(out)

}
