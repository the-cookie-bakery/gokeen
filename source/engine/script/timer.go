package script

// Timer is one scheduled script event.
type Timer struct {
	ID        string
	Event     string
	Args      Args
	Remaining float32
	Repeat    float32
}

// Timers is an ECS component storing an entity's scheduled script events.
type Timers struct {
	Items []Timer
}

// Add appends a timer, replacing an existing timer with the same ID.
func (t *Timers) Add(timer Timer) {
	if t == nil {

		return
	}

	for i := range t.Items {
		if timer.ID != "" && t.Items[i].ID == timer.ID {

			t.Items[i] = timer
			return
		}
	}
	t.Items = append(t.Items, timer)
}

// Cancel removes a scheduled timer by ID.
func (t *Timers) Cancel(id string) {
	if t == nil || id == "" {

		return
	}

	for i := range t.Items {
		if t.Items[i].ID == id {

			t.Items = append(t.Items[:i], t.Items[i+1:]...)
			return
		}
	}
}
