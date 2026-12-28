package main

import "gokeen/assets"
import "os"
import "path/filepath"
import "strings"

// fontSourceAssets discovers raw OTF/TTF font files under assets/common/fonts and
// returns shared source-manifest entries for them.
func fontSourceAssets(raw_root string) []assets.SourceAsset {

	var out []assets.SourceAsset
	font_root := filepath.Join(raw_root, "common", "fonts")
	_ = filepath.WalkDir(font_root, func(path string, d os.DirEntry, err error) error {

		if err == nil {

			if d.IsDir() == false {

				ext := strings.ToLower(filepath.Ext(d.Name()))
				if ext == ".otf" || ext == ".ttf" {

					rel, rel_err := filepath.Rel(raw_root, path)
					if rel_err == nil {

						group := filepath.Base(filepath.Dir(path))
						if group == "fonts" {

							group = strings.TrimSuffix(d.Name(), filepath.Ext(d.Name()))

						}
						out = append(out, assets.SourceAsset{
							ID: "shared/font/font/" + group, Kind: "font", Style: "shared",
							Category: "font", Group: group, Path: filepath.ToSlash(rel),
						})

					}

				}

			}
			return nil

		} else {
			return nil
		}

	})
	return out

}
