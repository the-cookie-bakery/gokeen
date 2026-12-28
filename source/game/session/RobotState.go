package session

type RobotState uint8

const (
	RobotPatrol RobotState = iota
	RobotAim
)
