package main

import "gokeen/toolchain/internal/blenderasset"
import "context"
import "os"
import "time"

func lintOne(blender, path string, timeout time.Duration) (blenderasset.Report, error) {

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	work, err := os.MkdirTemp("", "gokeen-lint-*")
	if err == nil {

		defer os.RemoveAll(work)
		cap, err := blenderasset.Extract(ctx, blender, path, work)
		if err == nil {

			report := blenderasset.Lint(cap)
			report.File = path
			return report, nil

		} else {
			return blenderasset.Report{}, err
		}

	} else {
		return blenderasset.Report{}, err
	}

}
