package ecs

// Each1 iterates every entity owning component T.
func Each1[T any](w *World, fn func(EntityID, *T)) {
	w.Store[T]().Each(fn)
}

// Each2 iterates entities owning both component A and component B.
func Each2[A, B any](w *World, fn func(EntityID, *A, *B)) {
	a := w.Store[A]()
	b := w.Store[B]()
	if a.Len() == 0 || b.Len() == 0 {

		return
	}

	if a.Len() <= b.Len() {

		a.Each(func(id EntityID, av *A) {
			if bv, ok := b.Get(id); ok == true {

				fn(id, av, bv)
			}
		})
		return
	}

	b.Each(func(id EntityID, bv *B) {
		if av, ok := a.Get(id); ok == true {

			fn(id, av, bv)
		}
	})
}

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
