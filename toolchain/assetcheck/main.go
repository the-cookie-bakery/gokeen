package main

import "flag"
import "fmt"
import "os"

func main() {

	pack_path := flag.String("pack", "assets/pack/gokeen.gkp", "asset pack to verify")
	level_dir := flag.String("levels", "levels/data", "level JSON directory")
	source_dir := flag.String("sources", "assets", "embedded source asset root directory")
	raw_dir := flag.String("raw", "", "raw authored asset root (defaults to repository assets/)")
	flag.Parse()
	if err := run(*pack_path, *level_dir, *source_dir, *raw_dir); err != nil {

		fmt.Fprintln(os.Stderr, "asset check failed:", err)
		os.Exit(1)

	}

}

var rawPackDirs = map[string]string{
	"shared": "common",
	"arena":  "arena",
	"keen1":  "keen1",
}
