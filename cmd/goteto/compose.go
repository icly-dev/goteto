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
		return nil, fmt.Errorf("%s: %q is not a composed replay: use create_replay to create a mutable replay", command, id)
	}
	return lf, nil
}

func requiredInt(command, field string, v *int) (int, error) {
	if v == nil {
		return 0, fmt.Errorf("%s: %s is required", command, field)
	}
	return *v, nil
}

func multilogSource(command, sourceID string, lf *loadedFile) error {
	if lf.mutable || lf.File.IsMultilog() {
		return nil
	}
	return fmt.Errorf("%s: source %q is not a multilog (.ttrm) replay: .ttr single-game files cannot contribute rounds", command, sourceID)
}

func sourceID(command, raw string) (string, error) {
	id := strings.TrimSpace(raw)
	if id == "" {
		return "", fmt.Errorf("%s: source_id is required", command)
	}
	return id, nil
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
		srcID := strings.TrimSpace(data.SourceID)
		src, err := s.file(srcID)
		if err != nil {
			return fmt.Errorf("create_replay: %w", err)
		}
		if err := multilogSource("create_replay", srcID, src); err != nil {
			return err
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
	srcID, err := sourceID("merge_round", data.SourceID)
	if err != nil {
		return err
	}
	round, err := requiredInt("merge_round", "round", data.Round)
	if err != nil {
		return err
	}
	src, err := s.file(srcID)
	if err != nil {
		return fmt.Errorf("merge_round: %w", err)
	}
	if err := multilogSource("merge_round", srcID, src); err != nil {
		return err
	}
	if err := lf.File.AppendRound(src.File, round); err != nil {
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
	round, err := requiredInt("remove_round", "round", data.Round)
	if err != nil {
		return err
	}
	if err := lf.File.RemoveRound(round); err != nil {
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
	srcID, err := sourceID("replace_round", data.SourceID)
	if err != nil {
		return err
	}
	round, err := requiredInt("replace_round", "round", data.Round)
	if err != nil {
		return err
	}
	sourceRound, err := requiredInt("replace_round", "source_round", data.SourceRound)
	if err != nil {
		return err
	}
	src, err := s.file(srcID)
	if err != nil {
		return fmt.Errorf("replace_round: %w", err)
	}
	if err := multilogSource("replace_round", srcID, src); err != nil {
		return err
	}
	if err := lf.File.ReplaceRound(round, src.File, sourceRound); err != nil {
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
	from, err := requiredInt("move_round", "from", data.From)
	if err != nil {
		return err
	}
	to, err := requiredInt("move_round", "to", data.To)
	if err != nil {
		return err
	}
	if err := lf.File.MoveRound(from, to); err != nil {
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
	round, err := requiredInt("swap_players", "round", data.Round)
	if err != nil {
		return err
	}
	from, err := requiredInt("swap_players", "from", data.From)
	if err != nil {
		return err
	}
	to, err := requiredInt("swap_players", "to", data.To)
	if err != nil {
		return err
	}
	if err := lf.File.SwapPlayers(round, from, to); err != nil {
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
