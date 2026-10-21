package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/icly-dev/goteto/internal/engine"
	"github.com/icly-dev/goteto/internal/replay"
	"github.com/icly-dev/goteto/internal/sim"
)

func traceWriter(f *os.File) io.Writer {
	if f == nil {
		return nil
	}
	return f
}

func runSimulate(args []string) int {
	var (
		dir     string
		file    string
		verbose bool
		round   int
		player  string
		asJSON  bool
		trace   string
	)
	fs := flag.NewFlagSet("simulate", flag.ContinueOnError)
	fs.StringVar(&dir, "dir", "", "directory of .ttrm replays")
	fs.StringVar(&file, "file", "", "single .ttrm replay")
	fs.BoolVar(&verbose, "v", false, "print every player")
	fs.IntVar(&round, "round", -1, "only this round index")
	fs.StringVar(&player, "player", "", "only this username")
	fs.BoolVar(&asJSON, "json", false, "emit results as JSON")
	fs.StringVar(&trace, "trace", "", "write per-frame engine trace to this file")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	var traceOut *os.File
	if trace != "" {
		f, err := os.Create(trace)
		if err != nil {
			fmt.Fprintf(os.Stderr, "goteto simulate: %v\n", err)
			return 1
		}
		defer f.Close()
		traceOut = f
	}
	var files []*replay.File
	if file != "" {
		f, err := replay.Load(file)
		if err != nil {
			fmt.Fprintf(os.Stderr, "goteto simulate: %v\n", err)
			return 1
		}
		files = []*replay.File{f}
	} else if dir != "" {
		var err error
		files, err = replay.LoadDir(dir)
		if err != nil {
			fmt.Fprintf(os.Stderr, "goteto simulate: %v\n", err)
		}
	} else {
		fmt.Fprintln(os.Stderr, "goteto simulate: -dir or -file is required")
		return 2
	}

	type jsonResult struct {
		File       string `json:"file"`
		Round      int    `json:"round"`
		Player     string `json:"player"`
		Error      string `json:"error,omitempty"`
		Pieces     int    `json:"pieces"`
		WantPieces int    `json:"want_pieces"`
		Lines      int    `json:"lines"`
		WantLines  int    `json:"want_lines"`
		GR         int    `json:"gr"`
		WantGR     int    `json:"want_gr"`
		GS         int    `json:"gs"`
		WantGS     int    `json:"want_gs"`
		GC         int    `json:"gc"`
		GA         int    `json:"ga"`
		WantGA     int    `json:"want_ga"`
		Reason     string `json:"reason"`
		WantReason string `json:"want_reason"`
		Dead       bool   `json:"dead"`
		DeadFrame  int    `json:"dead_frame"`
		Frames     int    `json:"frames"`
		Early      bool   `json:"early"`
	}
	var jsonOut []jsonResult
	var total, dead, matches, reasonMismatch, attackMismatch, statMismatch int
	for _, f := range files {
		for _, r := range sim.RunFileFilterTrace(f, round, player, traceWriter(traceOut)) {
			total++
			if r.Error != "" {
				fmt.Printf("%s round %d %s: ERROR %s\n", r.File, r.Round, r.Player, r.Error)
				continue
			}
			early := r.Dead && r.DeadFrame < r.Frames-10
			if r.Dead {
				dead++
			}
			if !early {
				matches++
			}
			if asJSON {
				jsonOut = append(jsonOut, jsonResult{
					File: r.File, Round: r.Round, Player: r.Player, Error: r.Error,
					Pieces: r.Stats.Pieces, WantPieces: r.Want.PiecesPlaced,
					Lines: r.Stats.Lines, WantLines: r.Want.Lines,
					GR: r.Stats.GarbageReceive, WantGR: r.Want.Garbage.Received,
					GS: r.Stats.GarbageSent, WantGS: r.Want.Garbage.Sent,
					GC:         r.Stats.GarbageCleared,
					Reason:     r.Reason,
					WantReason: r.WantReason,
					Dead:       r.Dead, DeadFrame: r.DeadFrame, Frames: r.Frames, Early: early,
				})
			}
			attackDiffers := r.Stats.GarbageAttack != r.Want.Garbage.Attack
			if attackDiffers {
				attackMismatch++
			}
			reasonDiffers := r.Dead && r.Reason != r.WantReason
			if reasonDiffers {
				reasonMismatch++
			}
			statDiffs := statDifferences(r.Stats, r.Want)
			if len(statDiffs) > 0 {
				statMismatch++
			}
			if !asJSON && len(statDiffs) > 0 {
				fmt.Printf("%s round %d %s: stats %s\n", r.File, r.Round, r.Player, strings.Join(statDiffs, " "))
			}
			if !asJSON && (verbose || early || reasonDiffers || attackDiffers) {
				fmt.Printf("%s round %d %s: pieces %d/%d lines %d/%d gr=%d/%d gs=%d/%d gc=%d dead=%v@%d frames=%d early=%v reason=%s/%s ga=%d/%d\n",
					r.File, r.Round, r.Player,
					r.Stats.Pieces, r.Want.PiecesPlaced,
					r.Stats.Lines, r.Want.Lines,
					r.Stats.GarbageReceive, r.Want.Garbage.Received,
					r.Stats.GarbageSent, r.Want.Garbage.Sent,
					r.Stats.GarbageCleared,
					r.Dead, r.DeadFrame, r.Frames, early, r.Reason, r.WantReason,
					r.Stats.GarbageAttack, r.Want.Garbage.Attack)
			}
		}
	}
	if asJSON {
		if jsonOut == nil {
			jsonOut = []jsonResult{}
		}
		enc := json.NewEncoder(os.Stdout)
		if err := enc.Encode(jsonOut); err != nil {
			fmt.Fprintf(os.Stderr, "goteto simulate: %v\n", err)
			return 1
		}
		return 0
	}
	fmt.Printf("players=%d dead=%d survived=%d early=%d reason_mismatch=%d attack_mismatch=%d stats_mismatch=%d\n", total, dead, matches, total-matches, reasonMismatch, attackMismatch, statMismatch)
	return 0
}

func statDifferences(got engine.Stats, want replay.Stats) []string {
	type pair struct {
		name      string
		got, want int
	}
	pairs := []pair{
		{"score", got.Score, want.Score},
		{"level", got.Level, want.Level},
		{"level_lines", got.LevelLines, want.LevelLines},
		{"level_lines_needed", got.LevelLinesNeeded, want.LevelLinesNeeded},
		{"topcombo", got.TopCombo, want.TopCombo},
		{"combopower", got.ComboPower, want.ComboPower},
		{"topbtb", got.TopBtb, want.TopB2B},
		{"btbpower", got.BtbPower, want.B2BPower},
		{"tspins", got.TSpins, want.TSpins},
		{"kills", got.Kills, want.Kills},
		{"garbage_received", got.GarbageReceive, want.Garbage.Received},
		{"garbage_sent", got.GarbageSent, want.Garbage.Sent},
		{"garbage_cleared", got.GarbageCleared, want.Garbage.Cleared},
		{"clears_singles", got.Clears.Singles, want.Clears["singles"]},
		{"clears_doubles", got.Clears.Doubles, want.Clears["doubles"]},
		{"clears_triples", got.Clears.Triples, want.Clears["triples"]},
		{"clears_quads", got.Clears.Quads, want.Clears["quads"]},
		{"clears_pentas", got.Clears.Pentas, want.Clears["pentas"]},
		{"clears_allclear", got.Clears.AllClear, want.Clears["allclear"]},
		{"clears_realtspins", got.Clears.RealTSpins, want.Clears["realtspins"]},
		{"clears_minitspins", got.Clears.Minitspins, want.Clears["minitspins"]},
		{"clears_minitspinsingles", got.Clears.MinitspinSingles, want.Clears["minitspinsingles"]},
		{"clears_tspinsingles", got.Clears.TSpinSingles, want.Clears["tspinsingles"]},
		{"clears_minitspindoubles", got.Clears.MinitspinDoubles, want.Clears["minitspindoubles"]},
		{"clears_tspindoubles", got.Clears.TSpinDoubles, want.Clears["tspindoubles"]},
		{"clears_minitspintriples", got.Clears.MinitspinTriples, want.Clears["minitspintriples"]},
		{"clears_tspintriples", got.Clears.TSpinTriples, want.Clears["tspintriples"]},
		{"clears_minitspinquads", got.Clears.MinitspinQuads, want.Clears["minitspinquads"]},
		{"clears_tspinquads", got.Clears.TSpinQuads, want.Clears["tspinquads"]},
		{"clears_tspinpentas", got.Clears.TSpinPentas, want.Clears["tspinpentas"]},
		{"finesse_faults", got.Finesse.Faults, want.Finesse.Faults},
		{"finesse_combo", got.Finesse.Combo, want.Finesse.Combo},
		{"finesse_perfect", got.Finesse.PerfectPieces, want.Finesse.PerfectPieces},
	}
	var out []string
	for _, p := range pairs {
		if p.got != p.want {
			out = append(out, fmt.Sprintf("%s=%d/%d", p.name, p.got, p.want))
		}
	}
	return out
}
