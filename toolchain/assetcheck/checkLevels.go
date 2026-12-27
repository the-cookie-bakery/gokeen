package main

import "fmt"
import "gokeen/assets"
import "gokeen/levels"
import "os"
import "path/filepath"
import "sort"

func checkLevels(level_dir string, store *assets.Store) error {

	entries, err := os.ReadDir(level_dir)
	if err == nil {

		var names []string
		for _, entry := range entries {

			if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
				continue
			}
			names = append(names, entry.Name())

		}
		sort.Strings(names)
		if len(names) != 0 {

			verified := 0
			for _, name := range names {

				data, err := os.ReadFile(filepath.Join(level_dir, name))
				if err == nil {

					lvl, err := levels.Load(data, levels.StoreResolver{Store: store}, levels.BuiltinRegistry())
					if err == nil {
						if err := levels.ValidateMeshesOnGrid(lvl, store); err == nil {

							fmt.Printf("level: %s style=%s geometry=%d entities=%d\n", lvl.ID, lvl.Style, len(lvl.Geometry), len(lvl.Entities))
							verified++

						} else {
							return fmt.Errorf("main.CheckLevels: Level %s: %w", lvl.ID, err)
						}
					} else {
						return fmt.Errorf("main.CheckLevels: Level %s: %w", name, err)
					}

				} else {
					return err
				}

			}
			if verified != 0 {
				return nil
			} else {
				return fmt.Errorf("main.CheckLevels: No levels verified")
			}

		} else {
			return fmt.Errorf("main.CheckLevels: No levels found in %s", level_dir)
		}

	} else {
		return err
	}

}
