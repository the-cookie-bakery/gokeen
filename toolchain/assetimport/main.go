package main

import "fmt"
import "os"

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
