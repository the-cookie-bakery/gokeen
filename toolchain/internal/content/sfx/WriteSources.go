package sfx

import "gokeen/assets"
import "os"
import "path/filepath"

// WriteSources writes auditionable 16-bit mono WAV files for every clip under
// the common asset root directory, colocated with the matching asset group.
func WriteSources(style_root string) ([]assets.SourceAsset, error) {

	for _, def := range Clips() {

		group, name := audioPathParts(def)
		rel := audioSourceRelativePath(group, name)
		path := filepath.Join(style_root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err == nil {

			pcm := toPCM(def.Samples)
			if err := os.WriteFile(path, wavFile(pcm, SampleRate, 1), 0o644); err != nil {
				return nil, err
			}

		} else {
			return nil, err
		}

	}
	return SourceAssets(), nil

}
