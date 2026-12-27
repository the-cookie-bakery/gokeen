package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gokeen/assets"
	"gokeen/toolchain/internal/blenderasset"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	cmd := os.Args[1]
	args := os.Args[2:]
	switch cmd {
	case "lint":
		os.Exit(runLint(args))
	case "build":
		os.Exit(runBuild(args))
	case "-h", "--help", "help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", cmd)
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprintln(os.Stderr, `usage:
  gokeen-assetimport lint [--json] [--blender PATH] <blend...>
  gokeen-assetimport build [--blender PATH] --out PACK.gkp <blend...>`)
}

func runLint(args []string) int {
	fs := flag.NewFlagSet("lint", flag.ContinueOnError)
	jsonOut := fs.Bool("json", false, "emit machine-readable JSON diagnostics")
	blender := fs.String("blender", "blender", "Blender executable")
	timeout := fs.Duration("timeout", 5*time.Minute, "per-file extraction timeout")
	if err := fs.Parse(args); err != nil {
		return 2
	}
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
		if report.HasErrors() {
			failed = true
		}
		if !*jsonOut {
			printReport(report)
		}
	}
	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(reports)
	}
	if failed {
		return 1
	}
	return 0
}

func lintOne(blender, path string, timeout time.Duration) (blenderasset.Report, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	work, err := os.MkdirTemp("", "gokeen-lint-*")
	if err != nil {
		return blenderasset.Report{}, err
	}
	defer os.RemoveAll(work)
	cap, err := blenderasset.Extract(ctx, blender, path, work)
	if err != nil {
		return blenderasset.Report{}, err
	}
	report := blenderasset.Lint(cap)
	report.File = path
	return report, nil
}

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

func runBuild(args []string) int {
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	blender := fs.String("blender", "blender", "Blender executable")
	out := fs.String("out", "", "output runtime pack for the compiled assets")
	timeout := fs.Duration("timeout", 5*time.Minute, "per-file extraction timeout")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if *out == "" || fs.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "build: --out and at least one .blend are required")
		return 2
	}
	pack := assets.NewPack()
	for _, path := range fs.Args() {
		compiled, report, err := compileOne(*blender, path, *timeout)
		if err != nil {
			fmt.Fprintf(os.Stderr, "%s: %v\n", path, err)
			return 1
		}
		printReport(report)
		if report.HasErrors() {
			return 1
		}
		blenderasset.MergeInto(pack, compiled)
	}
	data, err := assets.WritePack(pack)
	if err != nil {
		fmt.Fprintln(os.Stderr, "build:", err)
		return 1
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		fmt.Fprintln(os.Stderr, "build:", err)
		return 1
	}
	tmp := *out + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, "build:", err)
		return 1
	}
	if err := os.Rename(tmp, *out); err != nil {
		fmt.Fprintln(os.Stderr, "build:", err)
		return 1
	}
	ids := make([]string, 0, len(pack.Meshes))
	for id := range pack.Meshes {
		ids = append(ids, string(id))
	}
	sort.Strings(ids)
	fmt.Printf("wrote %s (%d bytes), meshes: %s\n", *out, len(data), strings.Join(ids, ", "))
	return 0
}

func compileOne(blender, path string, timeout time.Duration) (*assets.Pack, blenderasset.Report, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	work, err := os.MkdirTemp("", "gokeen-build-*")
	if err != nil {
		return nil, blenderasset.Report{}, err
	}
	defer os.RemoveAll(work)
	cap, err := blenderasset.Extract(ctx, blender, path, work)
	if err != nil {
		return nil, blenderasset.Report{}, err
	}
	report := blenderasset.Lint(cap)
	report.File = path
	if report.HasErrors() {
		return nil, report, nil
	}
	compiled, err := blenderasset.Compile(cap, work)
	if err != nil {
		return nil, report, err
	}
	return compiled, report, nil
}
