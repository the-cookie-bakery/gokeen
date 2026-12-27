package main

import "gokeen/toolchain/internal/blenderasset"
import "fmt"

func printReport(report blenderasset.Report) {

	errs, warns := 0, 0
	for _, d := range report.Diagnostics {
		if d.Severity == blenderasset.SeverityError {
			errs++
		} else {
			warns++
		}
	}
	fmt.Printf("%s: %s (%d errors, %d warnings)\n", report.Asset, report.File, errs, warns)
	for _, d := range report.Diagnostics {
		fmt.Printf("  %s\n", d.String())
	}

}
