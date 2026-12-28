package gameharness

func removeString(values []string, target string) []string {

	out := values[:0]
	for _, value := range values {
		if value != target {
			out = append(out, value)
		}
	}
	return out

}
