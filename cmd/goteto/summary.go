package main

import "fmt"

func (s *server) summary(req request) error {
	data, err := decodeData[summaryRequest](req.Data)
	if err != nil {
		return fmt.Errorf("summary data: %w", err)
	}
	lf, err := s.file(data.ID)
	if err != nil {
		return fmt.Errorf("summary: %w", err)
	}

	type playerAgg struct {
		id       string
		username string
		rounds   []roundSummary
		total    rateSummary
	}
	byKey := make(map[string]*playerAgg)
	var order []string
	for ri, round := range lf.File.Replay.Rounds {
		for _, p := range round {
			if !p.Active {
				continue
			}
			if data.Player != "" && p.Username != data.Player && p.ID != data.Player {
				continue
			}
			key := p.ID
			if key == "" {
				key = p.Username
			}
			a := byKey[key]
			if a == nil {
				a = &playerAgg{id: p.ID, username: p.Username}
				byKey[key] = a
				order = append(order, key)
			}
			stats := p.Replay.Results.Stats
			r := roundSummary{
				Round:   ri,
				Frames:  p.Replay.Frames,
				Pieces:  stats.PiecesPlaced,
				Attack:  stats.Garbage.Attack,
				Cleared: stats.Garbage.Cleared,
			}
			r.Seconds, r.APM, r.PPS, r.VS = rates(r.Frames, r.Pieces, r.Attack, r.Cleared)
			a.rounds = append(a.rounds, r)
			a.total.Frames += r.Frames
			a.total.Pieces += r.Pieces
			a.total.Attack += r.Attack
			a.total.Cleared += r.Cleared
		}
	}
	if len(order) == 0 {
		if data.Player != "" {
			return fmt.Errorf("summary: no active stats for player %q", data.Player)
		}
		return fmt.Errorf("summary: no active players")
	}

	out := summaryResponse{ID: lf.ID, File: lf.Path, Players: make([]playerSummary, 0, len(order))}
	for _, key := range order {
		a := byKey[key]
		a.total.Seconds, a.total.APM, a.total.PPS, a.total.VS = rates(
			a.total.Frames, a.total.Pieces, a.total.Attack, a.total.Cleared)
		out.Players = append(out.Players, playerSummary{
			ID:       a.id,
			Username: a.username,
			Rounds:   a.rounds,
			Total:    a.total,
		})
	}
	return s.respond("summary", out)
}

func rates(frames, pieces, attack, cleared int) (seconds, apm, pps, vs float64) {
	if frames <= 0 {
		return 0, 0, 0, 0
	}
	seconds = float64(frames) / 60
	apm = float64(attack) * 3600 / float64(frames)
	pps = float64(pieces) * 60 / float64(frames)
	vs = float64(attack+cleared) * 6000 / float64(frames)
	return seconds, apm, pps, vs
}
