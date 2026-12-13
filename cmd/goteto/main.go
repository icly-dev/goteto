package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	if len(os.Args) == 2 {
		switch os.Args[1] {
		case "-h", "--help", "help":
			usage(os.Stdout)
			return
		}
	}
	if len(os.Args) > 1 {
		fmt.Fprintln(os.Stderr, "goteto: the stdio server takes no arguments")
		usage(os.Stderr)
		os.Exit(2)
	}
	if err := runServer(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintf(os.Stderr, "goteto: %v\n", err)
		os.Exit(1)
	}
}

func usage(w io.Writer) {
	fmt.Fprint(w, `goteto - JSONL TETR.IO replay inspector

stdin and stdout carry one JSON object per line:
  {"command":"...","data":{...}}

commands:
  {"command":"hello","data":{"version":1}}
  {"command":"load","data":{"path":"replay.ttrm"}}
  {"command":"list","data":{}}
  {"command":"inspect","data":{"id":"r1","round":0,"player":"name","frame":0,"to":10}}
  {"command":"stream","data":{"id":"r1","round":0,"player":"name","frame":0,"to":10}}
  {"command":"simulate","data":{"id":"r1","round":0,"player":"name"}}
  {"command":"summary","data":{"id":"r1","player":"name"}}
  {"command":"unload","data":{"id":"r1"}}
  {"command":"ping","data":{}}

hello negotiates protocol version 1 and must be the first command; any other
command before it returns an error. inspect returns one frames array; stream
emits one "frame" response per frame and a final "stream" response. Errors
use {"command":"error","data":{...}}.
`)
}
