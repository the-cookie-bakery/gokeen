package script

// Component attaches one script module to an ECS entity.
type Component struct {
	Module  string
	State   map[string]any
	Enabled bool
}

// SetState stores a script-local value in the component state map.
func (c *Component) SetState(key string, value any) {

	if c.State == nil {

		c.State = make(map[string]any)
	}

	c.State[key] = value

}

// StateValue returns a script-local value.
func (c *Component) StateValue(key string) (any, bool) {

	if (c == nil || c.State == nil) == false {

		value, ok := c.State[key]
		return value, ok

	} else {
		return nil, false
	}

}
