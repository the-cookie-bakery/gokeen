package blenderasset

func rigRoleNames(r RigManifest) []string {

	var out []string
	add := func(s string) {
		if s != "" {
			out = append(out, s)
		}
	}
	add(r.Body)
	add(r.Jaw)
	add(r.Head)
	add(r.Weapon)
	for _, l := range r.Legs {

		add(l.Hip)
		add(l.Knee)
		add(l.End)
		add(l.Foot)

	}
	for _, e := range r.Eyes {

		add(e.Pivot)
		add(e.Gaze)

	}
	for _, a := range r.Arms {

		add(a.Upper)
		add(a.Lower)
		add(a.Hand)

	}
	return out

}
