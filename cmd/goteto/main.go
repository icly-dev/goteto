package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "replay":
		os.Exit(runReplay(os.Args[2:]))
	case "simulate":
		os.Exit(runSimulate(os.Args[2:]))
	case "inspect":
		os.Exit(runInspect(os.Args[2:]))
	case "-h", "--help", "help":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n", os.Args[1])
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `goteto - offline TETR.IO conformance tools

usage:
  goteto replay -dir DIR [-v] [-json]
  goteto simulate (-dir DIR | -file FILE) [-v]
  goteto inspect -file FILE [-round N] [-player NAME] [-frame N] [-to N]

replay reads .ttrm files and validates their event streams.
simulate runs replays through the local engine and reports early topouts.
inspect returns per-frame engine state and attack packets as JSON.
`)
}
