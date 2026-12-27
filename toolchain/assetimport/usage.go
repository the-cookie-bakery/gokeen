package main

import "fmt"
import "os"

func usage() {
	fmt.Fprintln(os.Stderr, `usage:
  gokeen-assetimport lint [--json] [--blender PATH] <blend...>
  gokeen-assetimport build [--blender PATH] --out PACK.gkp <blend...>`)
}
