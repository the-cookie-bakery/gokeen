package editor

func editFieldLoose(value *string, in UIInput, kind edFieldKind) {

	if in.pressed(keyBackspace) == true {

		runes := []rune(*value)
		if len(runes) > 0 {
			*value = string(runes[:len(runes)-1])
		}

	}
	for _, r := range in.Text {

		if r < 32 || r > 126 {
			continue
		}
		allowed := true
		switch kind {

		case edFieldInt:
			allowed = r >= '0' && r <= '9'

		case edFieldFloat, edFieldOptionalFloat:
			allowed = (r >= '0' && r <= '9') || r == '.' || r == '-' || r == '+'

		case edFieldText:

		default:
			allowed = false

		}
		if allowed == false {
			continue
		}
		limit := 32
		if kind == edFieldText {
			limit = 2048
		}
		if len([]rune(*value)) >= limit {
			break
		}
		*value += string(r)

	}

}
