package levels

func ValidTileKind(kind string) bool {

	for _, k := range tileKindOrder {
		if k == kind {
			return true
		}
	}
	return false

}
