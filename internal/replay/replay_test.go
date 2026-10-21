package replay

import (
	"os"
	"path/filepath"
	"testing"
)

const sample = `{
  "id": "abc",
  "version": 1,
  "users": [{"_id": "u1", "username": "player1"}],
  "replay": {
    "leaderboard": [],
    "rounds": [[{
      "id": "u1",
      "username": "player1",
      "active": true,
      "replay": {
        "frames": 60,
        "events": [
          {"frame": 0, "type": "start", "data": {}},
          {"frame": 1, "type": "keydown", "data": {"key": "moveLeft", "subframe": 0}},
          {"frame": 2, "type": "keyup", "data": {"key": "moveLeft", "subframe": 0.5}},
          {"frame": 59, "type": "end", "data": {}}
        ],
        "options": {"version": 19, "seed": 1234, "mission_type": "mission_versus", "handling": {"arr": 0, "das": 6}},
        "results": {"stats": {"lines": 0, "piecesplaced": 0, "finaltime": 983.3}}
      }
    }]]
  }
}`

const resultExport = `{
  "shortid": "o3rlV3q6h",
  "gametype": "40l",
  "user": {"_id": "u9", "username": "zaptor"},
  "endcontext": {"lines": 40, "piecesplaced": 106, "score": 14780, "garbage": {"sent": 0, "received": 0, "attack": 0, "cleared": 0}},
  "data": {
    "frames": 3746,
    "events": [
      {"frame": 0, "type": "start", "data": {}},
      {"frame": 0, "type": "full", "data": {"options": {"version": 15, "seed": 134212347}}},
      {"frame": 0, "type": "keydown", "data": {"key": "hardDrop", "subframe": 0.3}},
      {"frame": 0, "type": "end", "data": {"reason": "clear"}}
    ]
  }
}`

func TestLoadResultExport(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sprint.ttr")
	if err := os.WriteFile(path, []byte(resultExport), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	game := f.Replay.Rounds[0][0].Replay
	if game.Frames != 3746 || len(game.Events) != 4 {
		t.Fatalf("body = %d frames, %d events", game.Frames, len(game.Events))
	}
	if got := game.Options.Seed; got != 134212347 {
		t.Fatalf("seed = %d", got)
	}
	if got := f.Replay.Rounds[0][0].Username; got != "zaptor" {
		t.Fatalf("user = %q", got)
	}
	if got := game.Results.Stats.Lines; got != 40 {
		t.Fatalf("lines = %d", got)
	}
	if got := game.Results.GameOverReason; got != "clear" {
		t.Fatalf("reason = %q", got)
	}
}

func TestLoadDirSkipsUnreadableFiles(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a.ttr"), []byte(resultExport), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "b.ttr"), []byte("{not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "c.ttr"), []byte(resultExport), 0o644); err != nil {
		t.Fatal(err)
	}
	files, err := LoadDir(dir)
	if err == nil {
		t.Fatal("want an error naming the unreadable file")
	}
	if len(files) != 2 {
		t.Fatalf("loaded %d files, want 2", len(files))
	}
}
func TestLoadAndValidate(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "one.ttrm")
	if err := os.WriteFile(path, []byte(sample), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if f.Source != "one.ttrm" {
		t.Fatalf("source = %q", f.Source)
	}
	if got := f.Replay.Rounds[0][0].Replay.Options.Seed; got != 1234 {
		t.Fatalf("seed = %d", got)
	}
	opts := f.Replay.Rounds[0][0].Replay.Options
	if opts.Handling == nil || opts.Handling.DAS != 6 {
		t.Fatalf("handling = %+v", opts.Handling)
	}
	if _, ok := opts.Raw["seed"]; !ok {
		t.Fatal("raw options missing seed")
	}
	if errs := f.Replay.Rounds[0][0].Replay.Validate(); len(errs) != 0 {
		t.Fatalf("validate: %v", errs)
	}
}

func TestValidateUnknownKey(t *testing.T) {
	g := Game{Events: []Event{
		{Frame: 0, Type: "start"},
		{Frame: 1, Type: "keydown", Data: []byte(`{"key":"teleport"}`)},
		{Frame: 2, Type: "end"},
	}}
	if errs := g.Validate(); len(errs) == 0 {
		t.Fatal("expected unknown key error")
	}
}

const sampleSingle = `{
  "id": "solo",
  "version": 1,
  "gamemode": "40l",
  "users": [{"id": "u1", "username": "soloer"}],
  "replay": {
    "frames": 60,
    "events": [
      {"frame": 0, "type": "start", "data": {}},
      {"frame": 1, "type": "keydown", "data": {"key": "hardDrop", "subframe": 0}},
      {"frame": 59, "type": "end", "data": {}}
    ],
    "options": {"version": 19, "seed": 99, "mission_type": "mission_free", "handling": {"arr": 0, "das": 6}},
    "results": {"stats": {"lines": 40, "piecesplaced": 20, "finaltime": 983.3}}
  }
}`

func TestLoadSinglePlayerReplay(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "solo.ttr")
	if err := os.WriteFile(path, []byte(sampleSingle), 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if f.Source != "solo.ttr" || f.Gamemode != "40l" {
		t.Fatalf("source = %q gamemode = %q", f.Source, f.Gamemode)
	}
	players := f.Players()
	if len(players) != 1 {
		t.Fatalf("players = %d, want 1", len(players))
	}
	p := players[0]
	if p.Username != "soloer" {
		t.Fatalf("username = %q", p.Username)
	}
	if p.Replay.Options.Seed != 99 || len(p.Replay.Events) != 3 {
		t.Fatalf("seed = %d events = %d", p.Replay.Options.Seed, len(p.Replay.Events))
	}
	if got := p.Replay.Results.Stats.Lines; got != 40 {
		t.Fatalf("lines = %d, want the recorded 40", got)
	}
	if errs := p.Replay.Validate(); len(errs) != 0 {
		t.Fatalf("validate: %v", errs)
	}
}

func TestLoadDirReadsBothFormats(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{
		"a.ttrm": sample,
		"b.ttr":  sampleSingle,
		"c.json": sample,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	files, err := LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 {
		t.Fatalf("files = %d, want the .ttrm and .ttr only", len(files))
	}
	if files[0].Source != "a.ttrm" || files[1].Source != "b.ttr" {
		t.Fatalf("order = %q, %q", files[0].Source, files[1].Source)
	}
}
