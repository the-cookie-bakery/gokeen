package session

import maths "gokeen/engine/mathematics"

// DoorView is read-only door data used by rendering and LAN clients.
type DoorView struct {
	ID        string
	Position  maths.Vec3
	Yaw       float32
	Volume    maths.Vec3
	Radius    float32
	Link      string
	DestPos   *maths.Vec3
	DestYaw   float32
	Transport bool
}
