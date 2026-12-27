package blenderasset

import "context"
import _ "embed"
import "encoding/json"
import "fmt"
import "os"
import "os/exec"
import "path/filepath"

// Extract runs Blender headless on blendPath and returns the temporary capture.
// The capture's texture files live under workDir; callers should remove workDir
// when finished.
func Extract(ctx context.Context, blender_path, blend_path, work_dir string) (*Capture, error) {

	if blender_path == "" {
		blender_path = "blender"
	}
	abs_blend, err := filepath.Abs(blend_path)
	if err == nil {
		if err := os.MkdirAll(work_dir, 0o755); err == nil {

			script_path := filepath.Join(work_dir, "gokeen_extract.py")
			if err := os.WriteFile(script_path, extractScript, 0o644); err == nil {

				outJSON := filepath.Join(work_dir, "capture.json")
				cmd := exec.CommandContext(ctx, blender_path, "-b", abs_blend, "--python-exit-code", "1", "--python", script_path, "--", outJSON, work_dir)
				output, err := cmd.CombinedOutput()
				if err == nil {

					data, err := os.ReadFile(outJSON)
					if err == nil {

						var cap Capture
						if err := json.Unmarshal(data, &cap); err == nil {
							return &cap, nil
						} else {
							return nil, fmt.Errorf("blenderasset.Extract: Decode capture: %w", err)
						}

					} else {
						return nil, fmt.Errorf("blenderasset.Extract: Read capture: %w", err)
					}

				} else {
					return nil, fmt.Errorf("blenderasset.Extract: Blender extraction failed for %s: %w\n%s", blend_path, err, tail(string(output), 4000))
				}

			} else {
				return nil, err
			}

		} else {
			return nil, err
		}
	} else {
		return nil, err
	}

}

//go:embed extract.py
var extractScript []byte
