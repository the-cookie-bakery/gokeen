package script

func asFloat32(value any) float32 {
	switch number := value.(type) {

	case float32:
		return number

	case float64:
		return float32(number)

	case int:
		return float32(number)

	case int64:
		return float32(number)

	case uint64:
		return float32(number)

	default:
		return 0

	}
}
