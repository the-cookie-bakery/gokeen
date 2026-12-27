package main

import "os"
import "path/filepath"

func writeFileAtomic(path string, data []byte, mode os.FileMode) error {

	if err := os.MkdirAll(filepath.Dir(path), 0o755); err == nil {

		tmp := path + ".tmp"
		if err := os.WriteFile(tmp, data, mode); err == nil {

			if err := os.Rename(tmp, path); err != nil {

				_ = os.Remove(tmp)
				return err

			}
			return nil

		} else {
			return err
		}

	} else {
		return err
	}

}
