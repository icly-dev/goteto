package main

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/icly-dev/goteto/internal/replay"
	"github.com/icly-dev/goteto/internal/sim"
)

func (s *server) mutableFile(id, command string) (*loadedFile, error) {
	lf, err := s.file(id)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", command, err)
	}
	if !lf.mutable {
		return nil, fmt.Errorf("%s: %q is not a composed replay", command, id)
	}
	return lf, nil
}

func (s *server) resetRunners(lf *loadedFile) {
	lf.runners = make(map[runnerKey]*sim.Runner)
}

func (s *server) createReplay(req request) error {
	data, err := decodeData[createReplayRequest](req.Data)
	if err != nil {
		return fmt.Errorf("create_replay data: %w", err)
	}
	id := strings.TrimSpace(data.ID)
	if id == "" {
		return fmt.Errorf("create_replay: id is required")
	}
	if _, ok := s.files[id]; ok {
		return fmt.Errorf("create_replay: id %q is already in use", id)
	}
	buf := &replay.File{Source: id}
	if data.SourceID != "" {
		src, err := s.file(strings.TrimSpace(data.SourceID))
		if err != nil {
			return fmt.Errorf("create_replay: %w", err)
		}
		for i := range src.File.Replay.Rounds {
			if err := buf.AppendRound(src.File, i); err != nil {
				return fmt.Errorf("create_replay: %w", err)
			}
		}
	}
	lf := &loadedFile{
		ID:      id,
		File:    buf,
		mutable: true,
		runners: make(map[runnerKey]*sim.Runner),
	}
	s.files[id] = lf
	return s.respond("create_replay", loadInfo(lf))
}

func (s *server) mergeRound(req request) error {
	data, err := decodeData[mergeRoundRequest](req.Data)
	if err != nil {
		return fmt.Errorf("merge_round data: %w", err)
	}
	lf, err := s.mutableFile(strings.TrimSpace(data.ID), "merge_round")
	if err != nil {
		return err
	}
	src, err := s.file(strings.TrimSpace(data.SourceID))
	if err != nil {
		return fmt.Errorf("merge_round: %w", err)
	}
	if err := lf.File.AppendRound(src.File, data.Round); err != nil {
		return fmt.Errorf("merge_round: %w", err)
	}
	s.resetRunners(lf)
	return s.respond("merge_round", loadInfo(lf))
}

func (s *server) removeRound(req request) error {
	data, err := decodeData[removeRoundRequest](req.Data)
	if err != nil {
		return fmt.Errorf("remove_round data: %w", err)
	}
	lf, err := s.mutableFile(strings.TrimSpace(data.ID), "remove_round")
	if err != nil {
		return err
	}
	if err := lf.File.RemoveRound(data.Round); err != nil {
		return fmt.Errorf("remove_round: %w", err)
	}
	s.resetRunners(lf)
	return s.respond("remove_round", loadInfo(lf))
}

func (s *server) replaceRound(req request) error {
	data, err := decodeData[replaceRoundRequest](req.Data)
	if err != nil {
		return fmt.Errorf("replace_round data: %w", err)
	}
	lf, err := s.mutableFile(strings.TrimSpace(data.ID), "replace_round")
	if err != nil {
		return err
	}
	src, err := s.file(strings.TrimSpace(data.SourceID))
	if err != nil {
		return fmt.Errorf("replace_round: %w", err)
	}
	if err := lf.File.ReplaceRound(data.Round, src.File, data.SourceRound); err != nil {
		return fmt.Errorf("replace_round: %w", err)
	}
	s.resetRunners(lf)
	return s.respond("replace_round", loadInfo(lf))
}

func (s *server) moveRound(req request) error {
	data, err := decodeData[moveRoundRequest](req.Data)
	if err != nil {
		return fmt.Errorf("move_round data: %w", err)
	}
	lf, err := s.mutableFile(strings.TrimSpace(data.ID), "move_round")
	if err != nil {
		return err
	}
	if err := lf.File.MoveRound(data.From, data.To); err != nil {
		return fmt.Errorf("move_round: %w", err)
	}
	s.resetRunners(lf)
	return s.respond("move_round", loadInfo(lf))
}

func (s *server) swapPlayers(req request) error {
	data, err := decodeData[swapPlayersRequest](req.Data)
	if err != nil {
		return fmt.Errorf("swap_players data: %w", err)
	}
	lf, err := s.mutableFile(strings.TrimSpace(data.ID), "swap_players")
	if err != nil {
		return err
	}
	if err := lf.File.SwapPlayers(data.Round, data.From, data.To); err != nil {
		return fmt.Errorf("swap_players: %w", err)
	}
	s.resetRunners(lf)
	return s.respond("swap_players", loadInfo(lf))
}

func (s *server) showLeaderboard(req request) error {
	data, err := decodeData[showLeaderboardRequest](req.Data)
	if err != nil {
		return fmt.Errorf("show_leaderboard data: %w", err)
	}
	lf, err := s.file(strings.TrimSpace(data.ID))
	if err != nil {
		return fmt.Errorf("show_leaderboard: %w", err)
	}
	return s.respond("show_leaderboard", showLeaderboardResult{
		ID:          lf.ID,
		Leaderboard: lf.File.LeaderboardRaw(),
	})
}

func (s *server) editLeaderboard(req request) error {
	data, err := decodeData[editLeaderboardRequest](req.Data)
	if err != nil {
		return fmt.Errorf("edit_leaderboard data: %w", err)
	}
	lf, err := s.mutableFile(strings.TrimSpace(data.ID), "edit_leaderboard")
	if err != nil {
		return err
	}
	player := strings.TrimSpace(data.Player)
	if err := lf.File.EditLeaderboard(player, data.Username, data.Wins, data.Active); err != nil {
		return fmt.Errorf("edit_leaderboard: %w", err)
	}
	return s.respond("edit_leaderboard", showLeaderboardResult{
		ID:          lf.ID,
		Leaderboard: lf.File.LeaderboardRaw(),
	})
}

func (s *server) dumpReplay(req request) error {
	data, err := decodeData[dumpReplayRequest](req.Data)
	if err != nil {
		return fmt.Errorf("dump_replay data: %w", err)
	}
	lf, err := s.file(strings.TrimSpace(data.ID))
	if err != nil {
		return fmt.Errorf("dump_replay: %w", err)
	}
	b, err := lf.File.Dump()
	if err != nil {
		return fmt.Errorf("dump_replay: %w", err)
	}
	return s.respond("dump_replay", dumpReplayResult{
		ID:     lf.ID,
		Replay: json.RawMessage(b),
	})
}
