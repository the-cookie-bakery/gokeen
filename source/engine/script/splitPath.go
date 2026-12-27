package script

func splitPath(path string) []string {

	var parts []string
	start := 0
	for i := 0; i < len(path); i++ {
		if path[i] == '.' {

			if i > start {

				parts = append(parts, path[start:i])
			}
			start = i + 1

		}
	}
	if start < len(path) {

		parts = append(parts, path[start:])
	}
	return parts

}
