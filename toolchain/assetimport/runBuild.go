package main

import "gokeen/toolchain/internal/blenderasset"
import "flag"
import "fmt"
import "gokeen/assets"
import "os"
import "path/filepath"
import "sort"
import "strings"
import "time"

func runBuild(args []string) int {

	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	blender := fs.String("blender", "blender", "Blender executable")
	out := fs.String("out", "", "output runtime pack for the compiled assets")
	timeout := fs.Duration("timeout", 5*time.Minute, "per-file extraction timeout")
	if err := fs.Parse(args); err == nil {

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
			if report.HasErrors() == false {
				blenderasset.MergeInto(pack, compiled)
			} else {
				return 1
			}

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

	} else {
		return 2
	}

}
