package blenderasset

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

//go:embed extract.py
var extractScript []byte

// Extract runs Blender headless on blendPath and returns the temporary capture.
// The capture's texture files live under workDir; callers should remove workDir
// when finished.
func Extract(ctx context.Context, blenderPath, blendPath, workDir string) (*Capture, error) {
	if blenderPath == "" {
		blenderPath = "blender"
	}
	absBlend, err := filepath.Abs(blendPath)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(workDir, 0o755); err != nil {
		return nil, err
	}
	scriptPath := filepath.Join(workDir, "gokeen_extract.py")
	if err := os.WriteFile(scriptPath, extractScript, 0o644); err != nil {
		return nil, err
	}
	outJSON := filepath.Join(workDir, "capture.json")
	cmd := exec.CommandContext(ctx, blenderPath, "-b", absBlend, "--python-exit-code", "1", "--python", scriptPath, "--", outJSON, workDir)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("blender extraction failed for %s: %w\n%s", blendPath, err, tail(string(output), 4000))
	}
	data, err := os.ReadFile(outJSON)
	if err != nil {
		return nil, fmt.Errorf("read capture: %w", err)
	}
	var cap Capture
	if err := json.Unmarshal(data, &cap); err != nil {
		return nil, fmt.Errorf("decode capture: %w", err)
	}
	return &cap, nil
}

func tail(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[len(s)-n:]
}

// ReadPackedPNG returns the extracted packed texture bytes for an image.
func ReadPackedPNG(workDir string, img CaptureImage) ([]byte, error) {
	if img.File == "" {
		return nil, fmt.Errorf("image has no packed data")
	}
	return os.ReadFile(filepath.Join(workDir, filepath.FromSlash(img.File)))
}

// BlendFiles returns all .blend files under root, sorted, as paths relative to
// root using forward slashes.
func BlendFiles(root string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if strings.EqualFold(filepath.Ext(d.Name()), ".blend") {
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			files = append(files, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return files, nil
}
