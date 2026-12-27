package physics

// capsuleBodyContact computes a push-out contact between a capsule and a solid
// body using sampled capsule points.
func capsuleBodyContact(capsule Capsule, body *Body) (Contact, bool) {

	var best Contact
	has_contact := false
	for i := 0; i < 5; i++ {

		t := float32(i) / 4
		sample := capsule.A.Lerp(capsule.B, t)
		contact, ok := pointBodyContact(sample, capsule.Radius, body)
		if ok == false {

			continue
		}

		if has_contact == false || contact.Depth > best.Depth {

			best = contact
			has_contact = true

		}

	}

	return best, has_contact

}
