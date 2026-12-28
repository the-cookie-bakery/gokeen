package gameharness

func cloneOverlay(source map[string]ownedObject) map[string]ownedObject {

	out := make(map[string]ownedObject, len(source))
	for key, value := range source {
		out[key] = value
	}
	return out

}
