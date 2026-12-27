package levels

// KeyCardByID returns the canonical card for a letter or color alias.
func KeyCardByID(value string) (KeyCard, bool) {

	for _, card := range keyCards {

		if value == card.ID || value == card.Color || value == card.Letter || value == lowerASCII(card.Letter) {

			return card, true

		}

	}
	return KeyCard{}, false

}
