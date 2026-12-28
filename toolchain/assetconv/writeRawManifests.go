package main

import "fmt"
import "gokeen/assets"
import "os"
import "path/filepath"
import "sort"

func writeRawManifests(raw_root string, pack *assets.Pack, manifests map[string][]assets.SourceAsset) error {

	fonts := fontSourceAssets(raw_root)
	if len(fonts) > 0 {

		list := append([]assets.SourceAsset(nil), manifests["shared"]...)
		list = append(list, fonts...)
		manifests["shared"] = list

	}
	style_i_ds := make([]string, 0, len(pack.Styles))
	for id := range pack.Styles {
		style_i_ds = append(style_i_ds, string(id))
	}
	sort.Strings(style_i_ds)
	for _, style := range style_i_ds {

		pack_dir, ok := rawPackDirs[style]
		if ok == true {

			dir := filepath.Join(raw_root, pack_dir)
			if err := os.MkdirAll(dir, 0o755); err == nil {

				list := manifests[style]
				if list == nil {
					list = []assets.SourceAsset{}
				}
				sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
				manifest := assets.SourceManifest{
					FormatVersion: assets.SourceManifestVersion,
					Style:         style,
					Assets:        list,
				}
				data, err := manifest.Marshal()
				if err == nil {

					if err := writeFileAtomic(filepath.Join(dir, "manifest.json"), data, 0o644); err != nil {
						return err
					}

				} else {
					return err
				}

			} else {
				return err
			}

		} else {
			return fmt.Errorf("main.RawManifest: Style %q has no raw asset pack directory", style)
		}

	}
	return nil

}
