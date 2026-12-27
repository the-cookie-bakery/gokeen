package arena

// DrawTracers updates beam transforms for active tracers.
func DrawTracers(tracers []Tracer) {
	for i := range tracers {

		if tracers[i].ttl <= 0 {
			continue
		}
		start := tracers[i].start
		end := tracers[i].end
		if end.Sub(start).Length() < 0.05 {
			continue
		}
		tracers[i].instance.SetTransform(beamMatrix(start, end, 0.035))

	}
}
