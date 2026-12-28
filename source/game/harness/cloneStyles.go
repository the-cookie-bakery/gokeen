package gameharness

func cloneStyles(source map[string]string) map[string]string {

	out := make(map[string]string, len(source))
	for key, value := range source {
		out[key] = value
	}
	return out

}
