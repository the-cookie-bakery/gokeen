package components

import "gokeen/engine/ecs"
import maths "gokeen/engine/mathematics"

// DoorKind identifies level exit, sublevel, and portal transport doors.
type DoorKind string

const (
	DoorLevelExit DoorKind = "level_exit"
	DoorSublevel  DoorKind = "sublevel"
	DoorTransport DoorKind = "transport"
)

// Door is the component backing exits, sublevels, and portal doors.
type Door struct {
	ID          string
	Kind        DoorKind
	Position    maths.Vec3
	Yaw         float32
	Volume      maths.Vec3
	Radius      float32
	TargetLevel string
	TargetSpawn string
	ReturnSpawn string
	Link        string
	DestEntity  ecs.EntityID
	DestPos     *maths.Vec3
	DestYaw     float32
	Cooldown    float32
	ExitPos     *maths.Vec3
	ExitYaw     float32
	Inside      map[uint32]bool
	Cooldowns   map[uint32]float32
}
