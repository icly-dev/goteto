package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/icly-dev/goteto/internal/replay"
)

type replaySummary struct {
	Files       int            `json:"files"`
	Rounds      int            `json:"rounds"`
	Players     int            `json:"players"`
	MissionType map[string]int `json:"mission_type"`
	Versions    map[int]int    `json:"versions"`
	ParseErrors int            `json:"parse_errors"`
	BadFiles    []string       `json:"bad_files,omitempty"`
}

type replayFileReport struct {
	Name      string   `json:"name"`
	ID        string   `json:"id"`
	Rounds    int      `json:"rounds"`
	Players   int      `json:"players"`
	Mission   string   `json:"mission_type"`
	Version   int      `json:"version"`
	Events    int      `json:"events"`
	FinalTime float64  `json:"finaltime_ms"`
	Problems  []string `json:"problems,omitempty"`
}

func runReplay(args []string) int {
	var (
		dir     string
		verbose bool
		asJSON  bool
	)
	fs := flag.NewFlagSet("replay", flag.ContinueOnError)
	fs.StringVar(&dir, "dir", "", "directory of .ttrm replays")
	fs.BoolVar(&verbose, "v", false, "print one line per file")
	fs.BoolVar(&asJSON, "json", false, "write the report as JSON")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if dir == "" {
		fmt.Fprintln(os.Stderr, "goteto replay: -dir is required")
		return 2
	}

	files, err := replay.LoadDir(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "goteto replay: %v\n", err)
	}

	sum := replaySummary{
		Files:       len(files),
		MissionType: map[string]int{},
		Versions:    map[int]int{},
	}
	reports := make([]replayFileReport, 0, len(files))
	for _, f := range files {
		sum.Rounds += len(f.Replay.Rounds)
		sum.Versions[f.Version]++
		players := 0
		events := 0
		var finalTime float64
		var problems []string
		for _, round := range f.Replay.Rounds {
			players += len(round)
			for _, p := range round {
				sum.Players++
				sum.MissionType[p.Replay.Options.MissionType]++
				events += len(p.Replay.Events)
				if p.Replay.Results.Stats.FinalTime > finalTime {
					finalTime = p.Replay.Results.Stats.FinalTime
				}
				for _, e := range p.Replay.Validate() {
					problems = append(problems, p.Username+": "+e.Error())
				}
			}
		}
		if len(problems) > 0 {
			sum.BadFiles = append(sum.BadFiles, f.Source)
		}
		reports = append(reports, replayFileReport{
			Name:      f.Source,
			ID:        f.ID,
			Rounds:    len(f.Replay.Rounds),
			Players:   players,
			Mission:   missionOf(f),
			Version:   f.Version,
			Events:    events,
			FinalTime: finalTime,
			Problems:  problems,
		})
	}

	if asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(map[string]any{"summary": sum, "files": reports})
		return 0
	}

	fmt.Printf("files=%d rounds=%d players=%d events=%d\n",
		sum.Files, sum.Rounds, sum.Players, totalEvents(reports))
	fmt.Printf("mission_types=%v versions=%v\n", sum.MissionType, sum.Versions)
	fmt.Printf("files_with_problems=%d\n", len(sum.BadFiles))
	if verbose {
		w := bufio.NewWriter(os.Stdout)
		defer w.Flush()
		for _, r := range reports {
			fmt.Fprintf(w, "%-28s rounds=%-3d players=%-3d events=%-5d final=%.1fs",
				r.Name, r.Rounds, r.Players, r.Events, r.FinalTime/1000)
			if len(r.Problems) > 0 {
				fmt.Fprintf(w, " problems=%d: %s", len(r.Problems), r.Problems[0])
			}
			fmt.Fprintln(w)
		}
	}
	if len(sum.BadFiles) > 0 {
		return 1
	}
	return 0
}

func missionOf(f *replay.File) string {
	if len(f.Replay.Rounds) == 0 || len(f.Replay.Rounds[0]) == 0 {
		return ""
	}
	return f.Replay.Rounds[0][0].Replay.Options.MissionType
}

func totalEvents(reports []replayFileReport) int {
	n := 0
	for _, r := range reports {
		n += r.Events
	}
	return n
}
