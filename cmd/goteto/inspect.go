package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/icly-dev/goteto/internal/engine"
	"github.com/icly-dev/goteto/internal/replay"
	"github.com/icly-dev/goteto/internal/sim"
)

type inspectOutput struct {
	File      string         `json:"file"`
	Round     int            `json:"round"`
	Player    string         `json:"player"`
	LastFrame int            `json:"last_frame"`
	Frames    []inspectFrame `json:"frames"`
}

type inspectFrame struct {
	Frame   int                  `json:"frame"`
	View    engine.View          `json:"view"`
	Attacks []engine.AttackEvent `json:"attacks"`
}

func runInspect(args []string) int {
	var (
		file   string
		round  int
		player string
		from   int
		to     int
	)
	fs := flag.NewFlagSet("inspect", flag.ContinueOnError)
	fs.StringVar(&file, "file", "", "single .ttrm or .ttr replay")
	fs.IntVar(&round, "round", 0, "round index")
	fs.StringVar(&player, "player", "", "player name; required when the round has multiple active players")
	fs.IntVar(&from, "frame", 0, "first replay frame")
	fs.IntVar(&to, "to", -1, "last replay frame (defaults to -frame)")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if file == "" {
		fmt.Fprintln(os.Stderr, "goteto inspect: -file is required")
		return 2
	}

	f, err := replay.Load(file)
	if err != nil {
		fmt.Fprintf(os.Stderr, "goteto inspect: %v\n", err)
		return 1
	}
	r, err := sim.NewRunner(f, round, player)
	if err != nil {
		fmt.Fprintf(os.Stderr, "goteto inspect: %v\n", err)
		return 1
	}
	if to < 0 {
		to = from
	}
	if from < 0 || to < from || to > r.LastFrame() {
		fmt.Fprintf(os.Stderr, "goteto inspect: frame range %d..%d is outside 0..%d\n", from, to, r.LastFrame())
		return 2
	}
	if err := r.Seek(from); err != nil {
		fmt.Fprintf(os.Stderr, "goteto inspect: %v\n", err)
		return 1
	}

	out := inspectOutput{
		File:      file,
		Round:     r.Round(),
		Player:    r.Player(),
		LastFrame: r.LastFrame(),
		Frames:    make([]inspectFrame, 0, to-from+1),
	}
	for frame := from; frame <= to; frame++ {
		if frame > from && !r.Step() {
			break
		}
		attacks := r.Attacks()
		if attacks == nil {
			attacks = []engine.AttackEvent{}
		}
		out.Frames = append(out.Frames, inspectFrame{
			Frame:   frame,
			View:    r.View(),
			Attacks: attacks,
		})
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	if err := enc.Encode(out); err != nil {
		fmt.Fprintf(os.Stderr, "goteto inspect: %v\n", err)
		return 1
	}
	return 0
}
