package components

// Health stores current and maximum hit points.
type Health struct {
	Current      int
	Max          int
	Invulnerable float32
}

// Damage applies amount and reports whether the entity reached zero health.
func (h *Health) Damage(amount int) bool {

	if (h.Invulnerable > 0 || amount <= 0) == false {

		h.Current -= amount
		if h.Current < 0 {

			h.Current = 0
		}

		return h.Current == 0

	} else {
		return false
	}

}
