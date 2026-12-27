package main

import "gokeen/toolchain/internal/blenderasset"
import "encoding/json"
import "flag"
import "fmt"
import "os"
import "time"

func runLint(args []string) int {

	fs := flag.NewFlagSet("lint", flag.ContinueOnError)
	json_out := fs.Bool("json", false, "emit machine-readable JSON diagnostics")
	blender := fs.String("blender", "blender", "Blender executable")
	timeout := fs.Duration("timeout", 5*time.Minute, "per-file extraction timeout")
	if err := fs.Parse(args); err == nil {

		if fs.NArg() == 0 {

			fmt.Fprintln(os.Stderr, "lint: no .blend files given")
			return 2

		}
		reports := make([]blenderasset.Report, 0, fs.NArg())
		failed := false
		for _, path := range fs.Args() {

			report, err := lintOne(*blender, path, *timeout)
			if err != nil {

				fmt.Fprintf(os.Stderr, "%s: %v\n", path, err)
				failed = true
				continue

			}
			reports = append(reports, report)
			if report.HasErrors() == true {
				failed = true
			}
			if *json_out == false {
				printReport(report)
			}

		}
		if *json_out {

			enc := json.NewEncoder(os.Stdout)
			enc.SetIndent("", "  ")
			_ = enc.Encode(reports)

		}
		if failed == false {
			return 0
		} else {
			return 1
		}

	} else {
		return 2
	}

}
