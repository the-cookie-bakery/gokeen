package script

// mergeArgs returns event args overlaid with instruction args.
func mergeArgs(base Args, override Args) Args {

	if (base == nil && override == nil) == false {

		out := make(Args, len(base)+len(override))
		for key, value := range base {

			out[key] = value
		}

		for key, value := range override {

			out[key] = value
		}

		return out

	} else {
		return nil
	}

}
