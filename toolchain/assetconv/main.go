package main

import "flag"
import "fmt"
import "os"

func main() {

	pack_path := flag.String("pack", "assets/pack/gokeen.gkp", "asset pack path")
	level_dir := flag.String("levels", "levels/data", "output directory for level JSON")
	source_dir := flag.String("sources", "assets", "embedded source asset root directory")
	raw_dir := flag.String("raw", "", "raw authored asset root (defaults to <sources>/../../assets)")
	blender_path := flag.String("blender", "blender", "Blender executable for .blend assets")
	report_path := flag.String("report", "build/asset-report.json", "asset report path")
	force := flag.Bool("force", false, "overwrite existing generated files")
	flag.Parse()

	if err := run(*pack_path, *level_dir, *source_dir, *raw_dir, *blender_path, *report_path, *force); err != nil {

		fmt.Fprintln(os.Stderr, "asset conversion failed:", err)
		os.Exit(1)

	}

}

var styleDirs = map[string]string{
	"shared": "common",
	"arena":  "arena",
	"keen1":  "keen1",
}

var rawPackDirs = map[string]string{
	"shared": "common",
	"arena":  "arena",
	"keen1":  "keen1",
}
