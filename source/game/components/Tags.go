package components

// Tags stores arbitrary gameplay/scripting tags attached to an entity.
type Tags struct {
	Values []string
}

// Has reports whether tag is present.
func (t *Tags) Has(tag string) bool {

	if t == nil {

		return false
	}

	for _, value := range t.Values {
		if value == tag {

			return true
		}
	}

	return false

}

// Add appends tag if not already present.
func (t *Tags) Add(tag string) {

	if t == nil || tag == "" || t.Has(tag) == true {

		return
	}

	t.Values = append(t.Values, tag)

}

// Remove deletes tag if present.
func (t *Tags) Remove(tag string) {

	if t == nil {

		return
	}

	for i, value := range t.Values {
		if value == tag {

			t.Values = append(t.Values[:i], t.Values[i+1:]...)
			return

		}
	}

}
