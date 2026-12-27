package arena

import maths "gokeen/engine/mathematics"

func portalExitOrigin(exit_feet maths.Vec3, door_height float32) maths.Vec3 {
	return exit_feet.Add(maths.V3(0, door_height*0.5, 0))
}
