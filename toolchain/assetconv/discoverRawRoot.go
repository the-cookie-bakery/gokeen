package main

import "os"
import "path/filepath"

// discoverRawRoot finds the repository root by walking up from the embedded
// source tree, then returns its raw assets folder.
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
