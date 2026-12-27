package levels

import "fmt"

func EmbeddedLevelData(id LevelID) ([]byte, error) {

	data, err := embeddedLevels.ReadFile("data/" + string(id) + ".json")
	if err == nil {
		return data, nil
	} else {
		return nil, fmt.Errorf("levels.EmbeddedLevelData: Embedded level %q: %w", id, err)
	}

}
