package components

// Variables stores numeric script/gameplay variables on an entity.
type Variables struct {
	Values map[string]float32
}

// Get returns a variable value or zero when absent.
func (v *Variables) Get(name string) float32 {

	if (v == nil || v.Values == nil) == false {
		return v.Values[name]
	} else {
		return 0
	}

}

// Has reports whether a variable exists.
func (v *Variables) Has(name string) bool {

	if (v == nil || v.Values == nil) == false {

		_, ok := v.Values[name]
		return ok

	} else {
		return false
	}

}

// Set stores a variable value.
func (v *Variables) Set(name string, value float32) {

	if v == nil || name == "" {

		return
	}

	if v.Values == nil {

		v.Values = make(map[string]float32)
	}

	v.Values[name] = value

}

// Add increments a variable value.
func (v *Variables) Add(name string, amount float32) {

	if v == nil || name == "" {

		return
	}

	v.Set(name, v.Get(name)+amount)

}
