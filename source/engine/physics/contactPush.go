package physics

import maths "gokeen/engine/mathematics"

// Adjacent floor triangles may report the same penetration. Only add
// separation that hasn't already been supplied along this contact normal.
func contactPush(contacts []Contact) maths.Vec3 {

	var push maths.Vec3
	for _, contact := range contacts {

		remaining := contact.Depth - max(0, push.Dot(contact.Normal))
		if remaining > 0 {
			push = push.Add(contact.Normal.Scale(remaining))
		}

	}
	return push

}
