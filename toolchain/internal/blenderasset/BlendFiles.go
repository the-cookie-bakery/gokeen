package blenderasset

import "os"
import "path/filepath"
import "strings"

// BlendFiles returns all .blend files under root, sorted, as paths relative to
// root using forward slashes.
func BlendFiles(root string) ([]string, error) {

	var files []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {

		if err == nil {
			if d.IsDir() == true {
				return nil
			} else {

				if strings.EqualFold(filepath.Ext(d.Name()), ".blend") == true {

					rel, err := filepath.Rel(root, path)
					if err == nil {
						files = append(files, filepath.ToSlash(rel))
					} else {
						return err
					}

				}
				return nil

			}
		} else {
			return err
		}

	})
	if err == nil {
		return files, nil
	} else {
		return nil, err
	}

}
