package blenderasset

import "fmt"
import "os"
import "path/filepath"

// ReadPackedPNG returns the extracted packed texture bytes for an image.
func ReadPackedPNG(work_dir string, img CaptureImage) ([]byte, error) {

	if img.File != "" {
		return os.ReadFile(filepath.Join(work_dir, filepath.FromSlash(img.File)))
	} else {
		return nil, fmt.Errorf("blenderasset.ReadPackedPNG: Image has no packed data")
	}

}
