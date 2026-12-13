package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"

	"github.com/icly-dev/goteto/internal/replay"
	"github.com/icly-dev/goteto/internal/sim"
)

type server struct {
	out    *json.Encoder
	files  map[string]*loadedFile
	nextID int
}

type loadedFile struct {
	ID      string
	Path    string
	File    *replay.File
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
		stop, err := s.handle(req)
		if err != nil {
			if err := s.fail(req, err); err != nil {
				return err
			}
		}
		if stop {
			return nil
		}
	}
	return scanner.Err()
}

func (s *server) handle(req request) (bool, error) {
	switch req.Command {
	case "ping":
		return false, s.respond("pong", map[string]any{})
	case "load":
		return false, s.load(req)
	case "list":
		return false, s.list()
	case "unload":
		return false, s.unload(req)
	case "inspect":
		return false, s.inspect(req)
	case "stream":
		return false, s.stream(req)
	case "simulate":
		return false, s.simulate(req)
	case "summary":
		return false, s.summary(req)
	case "shutdown":
		if err := s.respond("shutdown", map[string]any{"ok": true}); err != nil {
			return false, err
		}
		return true, nil
	default:
		return false, fmt.Errorf("unknown command %q", req.Command)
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
	s.nextID++
	id := fmt.Sprintf("r%d", s.nextID)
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

func (s *server) unload(req request) error {
	data, err := decodeData[unloadRequest](req.Data)
	if err != nil {
		return fmt.Errorf("unload data: %w", err)
	}
	if _, ok := s.files[data.ID]; !ok {
		return fmt.Errorf("unload: unknown file id %q", data.ID)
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
