package main

import (
	"fmt"

	"github.com/icly-dev/goteto/internal/engine"
	"github.com/icly-dev/goteto/internal/sim"
)

func (s *server) timeline(req request) error {
	data, err := decodeData[timelineRequest](req.Data)
	if err != nil {
		return fmt.Errorf("timeline data: %w", err)
	}
	lf, err := s.file(data.ID)
	if err != nil {
		return fmt.Errorf("timeline: %w", err)
	}
	r, err := lf.runner(data.Round, data.Player)
	if err != nil {
		return fmt.Errorf("timeline: %w", err)
	}
	entries, err := collectTimeline(r)
	if err != nil {
		return fmt.Errorf("timeline: %w", err)
	}
	return s.respond("timeline", timelineResult{
		ID:        lf.ID,
		File:      lf.Path,
		Round:     r.Round(),
		Player:    r.Player(),
		LastFrame: r.LastFrame(),
		Entries:   entries,
	})
}

func collectTimeline(r *sim.Runner) ([]timelineEntry, error) {
	if err := r.Seek(0); err != nil {
		return nil, err
	}
	entries := make([]timelineEntry, 0)
	prev := engine.Stats{}
	last := r.LastFrame()
	for frame := 0; frame <= last; frame++ {
		if frame > 0 && !r.Step() {
			return nil, fmt.Errorf("runner stopped at frame %d", frame-1)
		}
		stats := r.Stats()
		delta := diffStats(prev, stats)
		prev = stats
		attacks := r.Attacks()
		if len(delta) == 0 && len(attacks) == 0 {
			continue
		}
		entries = append(entries, timelineEntry{Frame: frame, Stats: delta, Attacks: attacks})
	}
	return entries, nil
}

func diffStats(prev, cur engine.Stats) map[string]any {
	var out map[string]any
	add := func(key string, before, after int) {
		if before == after {
			return
		}
		if out == nil {
			out = make(map[string]any)
		}
		out[key] = after
	}
	add("combo", prev.Combo, cur.Combo)
	add("b2b", prev.B2B, cur.B2B)
	add("pieces", prev.Pieces, cur.Pieces)
	add("lines", prev.Lines, cur.Lines)
	add("garbage_sent", prev.GarbageSent, cur.GarbageSent)
	add("garbage_attack", prev.GarbageAttack, cur.GarbageAttack)
	add("garbage_receive", prev.GarbageReceive, cur.GarbageReceive)
	add("garbage_cleared", prev.GarbageCleared, cur.GarbageCleared)
	add("inputs", prev.Inputs, cur.Inputs)
	add("holds", prev.Holds, cur.Holds)
	add("score", prev.Score, cur.Score)
	add("level", prev.Level, cur.Level)
	add("level_lines", prev.LevelLines, cur.LevelLines)
	add("level_lines_needed", prev.LevelLinesNeeded, cur.LevelLinesNeeded)
	add("top_combo", prev.TopCombo, cur.TopCombo)
	add("combo_power", prev.ComboPower, cur.ComboPower)
	add("top_btb", prev.TopBtb, cur.TopBtb)
	add("btb_power", prev.BtbPower, cur.BtbPower)
	add("tspins", prev.TSpins, cur.TSpins)
	add("kills", prev.Kills, cur.Kills)
	if prev.Clears != cur.Clears {
		if out == nil {
			out = make(map[string]any)
		}
		out["clears"] = cur.Clears
	}
	if prev.Finesse != cur.Finesse {
		if out == nil {
			out = make(map[string]any)
		}
		out["finesse"] = cur.Finesse
	}
	return out
}
