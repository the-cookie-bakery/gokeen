package main

import "flag"
import "fmt"
import "os"

func main() {

	pack_path := flag.String("pack", "assets/pack/gokeen.gkp", "asset pack referenced by levels")
	level_dir := flag.String("levels", "levels/data", "level JSON directory")
	flag.Parse()
	result := run(*pack_path, *level_dir)
	if result != nil {

		fmt.Fprintln(os.Stderr, "level check failed:", result)
		os.Exit(1)

	}

}
