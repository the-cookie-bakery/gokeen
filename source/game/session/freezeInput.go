package session

func freezeInput(cmd Command) uint8 {

	var buttons uint8
	for i, down := range [...]bool{cmd.Forward > 0, cmd.Forward < 0, cmd.Strafe > 0, cmd.Strafe < 0, cmd.Jump, cmd.Fire} {
		if down == true {
			buttons |= 1 << i
		}
	}
	return buttons

}
