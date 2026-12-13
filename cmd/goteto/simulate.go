package main

import (
	"fmt"

	"github.com/icly-dev/goteto/internal/engine"
	"github.com/icly-dev/goteto/internal/replay"
	"github.com/icly-dev/goteto/internal/sim"
)

func (s *server) simulate(req request) error {
	data, err := decodeData[simulateRequest](req.Data)
	if err != nil {
		return fmt.Errorf("simulate data: %w", err)
	}
	lf, err := s.file(data.ID)
	if err != nil {
		return fmt.Errorf("simulate: %w", err)
	}
	round := -1
	if data.Round != nil {
		round = *data.Round
	}
	results := sim.RunFileFilter(lf.File, round, data.Player)
	out := simulateResponse{
		ID:      lf.ID,
		File:    lf.Path,
		Results: make([]simulateResult, 0, len(results)),
	}
	for _, r := range results {
		early := r.Dead && r.DeadFrame < r.Frames-10
		diffs := statDifferences(r.Stats, r.Want)
		item := simulateResult{
			File:       lf.Path,
			Round:      r.Round,
			Player:     r.Player,
			Error:      r.Error,
			Pieces:     r.Stats.Pieces,
			WantPieces: r.Want.PiecesPlaced,
			Lines:      r.Stats.Lines,
			WantLines:  r.Want.Lines,
			GR:         r.Stats.GarbageReceive,
			WantGR:     r.Want.Garbage.Received,
			GS:         r.Stats.GarbageSent,
			WantGS:     r.Want.Garbage.Sent,
			GC:         r.Stats.GarbageCleared,
			GA:         r.Stats.GarbageAttack,
			WantGA:     r.Want.Garbage.Attack,
			Reason:     r.Reason,
			WantReason: r.WantReason,
			Dead:       r.Dead,
			DeadFrame:  r.DeadFrame,
			Frames:     r.Frames,
			Early:      early,
			StatDiffs:  diffs,
		}
		out.Results = append(out.Results, item)
		out.Summary.Players++
		if r.Error != "" {
			out.Summary.Errors++
			continue
		}
		if r.Dead {
			out.Summary.Dead++
		} else {
			out.Summary.Survived++
		}
		if early {
			out.Summary.Early++
		}
		if r.Stats.GarbageAttack != r.Want.Garbage.Attack {
			out.Summary.AttackMismatch++
		}
		if r.Dead && r.Reason != r.WantReason {
			out.Summary.ReasonMismatch++
		}
		if len(diffs) > 0 {
			out.Summary.StatsMismatch++
		}
	}
	return s.respond("simulate", out)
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
