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
  {"command":"describe","data":{"id":"r1"}}
  {"command":"inspect","data":{"id":"r1","round":0,"player":"name","frame":0,"to":10}}
  {"command":"stream","data":{"id":"r1","round":0,"player":"name","frame":0,"to":10}}
  {"command":"timeline","data":{"id":"r1","round":0,"player":"name"}}
  {"command":"simulate","data":{"id":"r1","round":0,"player":"name"}}
  {"command":"summary","data":{"id":"r1","player":"name"}}
  {"command":"unload","data":{"id":"r1"}}
  {"command":"create_replay","data":{"id":"custom_1","source_id":"r1"}}
  {"command":"merge_round","data":{"id":"custom_1","source_id":"r1","round":0}}
  {"command":"remove_round","data":{"id":"custom_1","round":0}}
  {"command":"replace_round","data":{"id":"custom_1","round":0,"source_id":"r1","source_round":2}}
  {"command":"move_round","data":{"id":"custom_1","from":0,"to":1}}
  {"command":"swap_players","data":{"id":"custom_1","round":0,"from":1,"to":0}}
  {"command":"show_leaderboard","data":{"id":"custom_1"}}
  {"command":"edit_leaderboard","data":{"id":"custom_1","player":"alice","username":"player"}}
  {"command":"dump_replay","data":{"id":"custom_1"}}
  {"command":"ping","data":{}}

hello negotiates protocol version 1 and must be the first command; any other
command before it returns an error. inspect returns one frames array; stream
emits one "frame" response per frame and a final "stream" response; timeline
returns compact stat changes and attacks without board views. Errors use
{"command":"error","data":{...}}.
`)
}
