package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"runtime/debug"
	"sort"
	"strings"

	"github.com/icly-dev/goteto/internal/replay"
	"github.com/icly-dev/goteto/internal/sim"
)

type server struct {
	out        *json.Encoder
	files      map[string]*loadedFile
	nextID     int
	negotiated bool
}

type loadedFile struct {
	ID      string
	Path    string
	File    *replay.File
	mutable bool
	runners map[runnerKey]*sim.Runner
}

type runnerKey struct {
	round  int
	player string
}

func runServer(in io.Reader, out io.Writer) error {
	s := &server{
		out:   json.NewEncoder(out),
		files: make(map[string]*loadedFile),
	}
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 0, 64*1024), 1<<20)
	for scanner.Scan() {
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		var req request
		if err := json.Unmarshal(line, &req); err != nil {
			if err := s.fail(request{}, fmt.Errorf("decode request: %w", err)); err != nil {
				return err
			}
			continue
		}
		if err := s.handle(req); err != nil {
			if err := s.fail(req, err); err != nil {
				return err
			}
		}
	}
	return scanner.Err()
}

func (s *server) handle(req request) error {
	if req.Command == "hello" {
		return s.hello(req)
	}
	if !s.negotiated {
		return errors.New(`hello required before other commands: send {"command":"hello","data":{"version":1}} first`)
	}
	switch req.Command {
	case "ping":
		return s.respond("pong", map[string]any{})
	case "load":
		return s.load(req)
	case "list":
		return s.list()
	case "describe":
		return s.describe(req)
	case "unload":
		return s.unload(req)
	case "inspect":
		return s.inspect(req)
	case "stream":
		return s.stream(req)
	case "timeline":
		return s.timeline(req)
	case "simulate":
		return s.simulate(req)
	case "summary":
		return s.summary(req)
	case "create_replay":
		return s.createReplay(req)
	case "merge_round":
		return s.mergeRound(req)
	case "remove_round":
		return s.removeRound(req)
	case "replace_round":
		return s.replaceRound(req)
	case "move_round":
		return s.moveRound(req)
	case "swap_players":
		return s.swapPlayers(req)
	case "show_leaderboard":
		return s.showLeaderboard(req)
	case "edit_leaderboard":
		return s.editLeaderboard(req)
	case "dump_replay":
		return s.dumpReplay(req)
	default:
		return fmt.Errorf("unknown command %q", req.Command)
	}
}

func (s *server) respond(command string, data any) error {
	return s.out.Encode(response{Command: command, Data: data})
}

func (s *server) fail(req request, err error) error {
	return s.respond("error", map[string]any{
		"request": req.Command,
		"message": err.Error(),
	})
}

func (s *server) hello(req request) error {
	data, err := decodeData[helloRequest](req.Data)
	if err != nil {
		return fmt.Errorf("hello data: %w", err)
	}
	if data.Version == nil {
		return errors.New("hello: version is required")
	}
	if *data.Version != protocolVersion {
		return fmt.Errorf("hello: unsupported protocol version %d (this server speaks %d)", *data.Version, protocolVersion)
	}
	s.negotiated = true
	return s.respond("hello", helloResult{Version: protocolVersion, Commands: commandNames, Build: buildID()})
}

var commandNames = []string{
	"hello", "ping", "load", "list", "describe", "unload", "inspect", "stream", "timeline", "simulate", "summary",
	"create_replay", "merge_round", "remove_round", "replace_round", "move_round", "swap_players",
	"show_leaderboard", "edit_leaderboard", "dump_replay",
}

func buildID() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	revision := ""
	for _, setting := range info.Settings {
		if setting.Key == "vcs.revision" {
			revision = setting.Value
		}
	}
	if revision != "" {
		if len(revision) > 12 {
			revision = revision[:12]
		}
		return revision
	}
	if info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return ""
}

func (s *server) load(req request) error {
	data, err := decodeData[loadRequest](req.Data)
	if err != nil {
		return fmt.Errorf("load data: %w", err)
	}
	path := strings.TrimSpace(data.Path)
	if path == "" {
		return errors.New("load: path is required")
	}
	f, err := replay.Load(path)
	if err != nil {
		return fmt.Errorf("load: %w", err)
	}
	var id string
	for {
		s.nextID++
		id = fmt.Sprintf("r%d", s.nextID)
		if _, taken := s.files[id]; !taken {
			break
		}
	}
	lf := &loadedFile{
		ID:      id,
		Path:    path,
		File:    f,
		runners: make(map[runnerKey]*sim.Runner),
	}
	s.files[id] = lf
	return s.respond("load", loadInfo(lf))
}

func (s *server) list() error {
	ids := make([]string, 0, len(s.files))
	for id := range s.files {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	files := make([]fileInfo, 0, len(ids))
	for _, id := range ids {
		lf := s.files[id]
		players := 0
		for _, round := range lf.File.Replay.Rounds {
			players += len(round)
		}
		files = append(files, fileInfo{
			ID:      lf.ID,
			Path:    lf.Path,
			File:    lf.File.Source,
			Rounds:  len(lf.File.Replay.Rounds),
			Players: players,
		})
	}
	return s.respond("list", listResult{Files: files})
}

func (s *server) describe(req request) error {
	data, err := decodeData[describeRequest](req.Data)
	if err != nil {
		return fmt.Errorf("describe data: %w", err)
	}
	lf, err := s.file(strings.TrimSpace(data.ID))
	if err != nil {
		return fmt.Errorf("describe: %w", err)
	}
	return s.respond("describe", loadInfo(lf))
}

func (s *server) unload(req request) error {
	data, err := decodeData[unloadRequest](req.Data)
	if err != nil {
		return fmt.Errorf("unload data: %w", err)
	}
	if _, err := s.file(data.ID); err != nil {
		return fmt.Errorf("unload: %w", err)
	}
	delete(s.files, data.ID)
	return s.respond("unload", map[string]any{"id": data.ID, "unloaded": true})
}

func (s *server) file(id string) (*loadedFile, error) {
	if id == "" {
		return nil, errors.New("id is required")
	}
	lf, ok := s.files[id]
	if !ok {
		return nil, fmt.Errorf("unknown file id %q", id)
	}
	return lf, nil
}

func (lf *loadedFile) runner(round int, player string) (*sim.Runner, error) {
	key := runnerKey{round: round, player: player}
	if r, ok := lf.runners[key]; ok {
		return r, nil
	}
	r, err := sim.NewRunner(lf.File, round, player)
	if err != nil {
		return nil, err
	}
	lf.runners[key] = r
	return r, nil
}

func loadInfo(lf *loadedFile) loadResult {
	f := lf.File
	res := loadResult{
		ID:        lf.ID,
		Path:      lf.Path,
		File:      f.Source,
		Version:   f.Version,
		Gamemode:  f.Gamemode,
		Timestamp: f.TS,
		RoundInfo: make([]roundInfo, 0, len(f.Replay.Rounds)),
	}
	for ri, round := range f.Replay.Rounds {
		info := roundInfo{Index: ri, Players: make([]playerInfo, 0, len(round))}
		for _, p := range round {
			res.Players++
			res.Events += len(p.Replay.Events)
			if p.Replay.Results.Stats.FinalTime > res.FinalTime {
				res.FinalTime = p.Replay.Results.Stats.FinalTime
			}
			for _, err := range p.Replay.Validate() {
				res.Problems = append(res.Problems, p.Username+": "+err.Error())
			}
			info.Players = append(info.Players, playerInfo{
				ID:       p.ID,
				Username: p.Username,
				Active:   p.Active,
				GameID:   p.Replay.Options.GameID,
				Frames:   p.Replay.Frames,
				Winner:   p.Replay.Results.GameOverReason == "winner",
				Reason:   p.Replay.Results.GameOverReason,
			})
		}
		res.Rounds++
		res.RoundInfo = append(res.RoundInfo, info)
	}
	res.MissionType = missionOf(f)
	return res
}

func missionOf(f *replay.File) string {
	if len(f.Replay.Rounds) == 0 || len(f.Replay.Rounds[0]) == 0 {
		return ""
	}
	return f.Replay.Rounds[0][0].Replay.Options.MissionType
}
