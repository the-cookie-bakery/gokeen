package menu

import gameui "gokeen/game/presentation/ui"

func editField(value *string, in gameui.Input, max_len int, is_numeric bool) {

	if in.Pressed(gameui.KeyBackspace) == true {

		runes := []rune(*value)
		if len(runes) > 0 {
			*value = string(runes[:len(runes)-1])
		}

	}
	for _, r := range in.Text {

		if r < 32 || r > 126 {
			continue
		}
		if is_numeric && (r < '0' || r > '9') {
			continue
		}
		if len([]rune(*value)) >= max_len {
			break
		}
		*value += string(r)

	}

}
