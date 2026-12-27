package assets

func LoadEmbedded() (*Pack, error) {
	return ReadPack(embeddedPack)
}
