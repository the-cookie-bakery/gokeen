package main

import "gokeen/toolchain/internal/blenderasset"
import "context"
import "gokeen/assets"
import "os"
import "time"

func compileOne(blender, path string, timeout time.Duration) (*assets.Pack, blenderasset.Report, error) {

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	work, err := os.MkdirTemp("", "gokeen-build-*")
	if err == nil {

		defer os.RemoveAll(work)
		cap, err := blenderasset.Extract(ctx, blender, path, work)
		if err == nil {

			report := blenderasset.Lint(cap)
			report.File = path
			if report.HasErrors() == false {

				compiled, err := blenderasset.Compile(cap, work)
				if err == nil {
					return compiled, report, nil
				} else {
					return nil, report, err
				}

			} else {
				return nil, report, nil
			}

		} else {
			return nil, blenderasset.Report{}, err
		}

	} else {
		return nil, blenderasset.Report{}, err
	}

}
