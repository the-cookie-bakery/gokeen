package ecs

// Each3 iterates entities owning components A, B, and C.
func Each3[A, B, C any](w *World, fn func(EntityID, *A, *B, *C)) {

	a := w.Store[A]()
	b := w.Store[B]()
	c := w.Store[C]()
	if a.Len() == 0 || b.Len() == 0 || c.Len() == 0 {

		return
	}

	a.Each(func(id EntityID, av *A) {

		bv, has_b := b.Get(id)
		if has_b == false {

			return
		}

		cv, has_c := c.Get(id)
		if has_c == false {

			return
		}

		fn(id, av, bv, cv)

	})

}
