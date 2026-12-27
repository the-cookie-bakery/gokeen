package main

import "gokeen/assets"
import "os"
import "path/filepath"
import "sort"

func writeAudioManifest(sources_root string, audio_sources []assets.SourceAsset) error {

	list := append([]assets.SourceAsset(nil), audio_sources...)
	sort.Slice(list, func(i, j int) bool { return list[i].ID < list[j].ID })
	manifest := assets.SourceManifest{
		FormatVersion: assets.SourceManifestVersion,
		Style:         "shared",
		Assets:        list,
	}
	data, err := manifest.Marshal()
	if err == nil {

		dir := filepath.Join(sources_root, styleDirs["shared"])
		if err := os.MkdirAll(dir, 0o755); err == nil {
			return writeFileAtomic(filepath.Join(dir, "assets.json"), data, 0o644)
		} else {
			return err
		}

	} else {
		return err
	}

}
