package assets

func totalPayload(sections []section) int {

	n := 0
	for _, s := range sections {
		n += len(s.payload)
	}
	return n

}
