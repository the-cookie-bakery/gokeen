package main

import "os"
import "path/filepath"

func discoverRawRoot(sources_root string) string {

	dir, err := filepath.Abs(sources_root)
	if err == nil {
		for {

			if _, stat_err := os.Stat(filepath.Join(dir, ".git")); stat_err == nil {
				return filepath.Join(dir, "assets")
			} else {

				parent := filepath.Dir(dir)
				if parent == dir {
					break
				}
				dir = parent

			}

		}
	}
	return "assets"

}
