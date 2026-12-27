package main

import "fmt"
import "os"
import "path/filepath"
import "strings"

func checkNoGeneratedMirrors(style_dir string) error {
	return filepath.Walk(style_dir, func(path string, info os.FileInfo, err error) error {

		if err == nil {

			if info.IsDir() == true {

				if info.Name() != "textures" {
					return nil
				} else {
					return fmt.Errorf("main.CheckNoGeneratedMirrors: Generated texture mirror directory is not allowed: %s", path)
				}

			}
			switch strings.ToLower(filepath.Ext(info.Name())) {

			case ".gltf", ".glb", ".bin", ".png":
				return fmt.Errorf("main.CheckNoGeneratedMirrors: Generated asset mirror is not allowed under source assets: %s", path)
			}
			return nil

		} else {
			return err
		}

	})
}
