package ecs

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
