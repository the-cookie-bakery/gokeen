package levels

func LoadEmbedded(id LevelID, resolver AssetResolver, registry *Registry) (*Level, error) {

	data, err := EmbeddedLevelData(id)
	if err == nil {
		return Load(data, resolver, registry)
	} else {
		return nil, err
	}

}
