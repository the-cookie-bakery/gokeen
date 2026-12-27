package script

// cloneArgs copies an argument map so recorded events remain stable.
func cloneArgs(source Args) Args {

	if source != nil {

		out := make(Args, len(source))
		for key, value := range source {

			out[key] = value
		}

		return out

	} else {
		return nil
	}

}
