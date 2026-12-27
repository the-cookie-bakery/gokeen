package main

import "fmt"
import "gokeen/assets"
import "path/filepath"

func loadStyles(sources_root string, pack *assets.Pack) error {

	found := 0
	for styleID, dir := range styleDirs {

		style_path := filepath.Join(sources_root, dir, "style.json")
		style, err := assets.LoadStyleFile(style_path)
		if err == nil {
			if string(style.ID) != styleID {
				return fmt.Errorf("main.LoadStyles: Style directory %q declares id %q", dir, style.ID)
			} else {

				pack.Styles[style.ID] = *style
				found++

			}
		} else {
			return err
		}

	}
	if found != 0 {
		return nil
	} else {
		return fmt.Errorf("main.LoadStyles: No styles found in %s", sources_root)
	}

}
