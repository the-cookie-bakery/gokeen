package assets

import "fmt"
import "os"

func LoadStyleFile(path string) (*Style, error) {

	data, err := os.ReadFile(path)
	if err == nil {

		s, err := LoadStyle(data)
		if err == nil {
			return s, nil
		} else {
			return nil, fmt.Errorf("%s: %w", path, err)
		}

	} else {
		return nil, err
	}

}
