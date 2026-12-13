// Package replay reads TETR.IO replay files. The current format is JSON: .ttrm
// holds a multilog of rounds, .ttr holds a single solo or custom game.
package replay

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type File struct {
	ID       string `json:"id"`
	Gamemode string `json:"gamemode"`
	TS       string `json:"ts"`
	Users    []User `json:"users"`
	Replay   Data   `json:"replay"`
	Version  int    `json:"version"`
	Source   string `json:"-"`
	// RawHeader holds the top-level objects other than users and replay for
	// multilog documents, so Dump can splice them back verbatim.
	RawHeader map[string]json.RawMessage `json:"-"`
	// RawUsers and RawLeaderboard hold the verbatim user and leaderboard
	// objects of a multilog document.
	RawUsers       []json.RawMessage `json:"-"`
	RawLeaderboard []json.RawMessage `json:"-"`
	// RawRounds[i][j] is the verbatim player object behind Replay.Rounds[i][j];
	// nil for single-game documents, which have no multilog player wrapper.
	RawRounds [][]json.RawMessage `json:"-"`
}

type User struct {
	ID       string `json:"_id"`
	Username string `json:"username"`
}

// Rounds[i] is one game; each entry is a player.
type Data struct {
	Leaderboard []LeaderboardEntry `json:"leaderboard"`
	Rounds      [][]Player         `json:"rounds"`
}

type LeaderboardEntry struct {
	ID       string          `json:"id"`
	Username string          `json:"username"`
	Wins     int             `json:"wins"`
	Stats    json.RawMessage `json:"stats"`
}

type Player struct {
	ID           string          `json:"id"`
	Username     string          `json:"username"`
	Active       bool            `json:"active"`
	Alive        bool            `json:"alive"`
	NaturalOrder int             `json:"naturalorder"`
	Lifetime     json.RawMessage `json:"lifetime"`
	Stats        json.RawMessage `json:"stats"`
	Replay       Game            `json:"replay"`
}

type Game struct {
	Frames  int     `json:"frames"`
	Events  []Event `json:"events"`
	Options Options `json:"options"`
	Results Results `json:"results"`
}

type Event struct {
	Frame int             `json:"frame"`
	Type  string          `json:"type"`
	Data  json.RawMessage `json:"data"`
}

type KeyData struct {
	Key      string  `json:"key"`
	Subframe float64 `json:"subframe"`
	Hoisted  bool    `json:"hoisted"`
}

type IGEData struct {
	ID    int             `json:"id"`
	Frame int             `json:"frame"`
	Type  string          `json:"type"`
	Data  json.RawMessage `json:"data"`
}

type Handling struct {
	ARR      float64 `json:"arr"`
	DAS      float64 `json:"das"`
	DCD      float64 `json:"dcd"`
	SDF      float64 `json:"sdf"`
	SafeLock bool    `json:"safelock"`
	Cancel   bool    `json:"cancel"`
	May20G   bool    `json:"may20g"`
	IRS      string  `json:"irs"`
	IHS      string  `json:"ihs"`
}

type Results struct {
	GameOverReason string `json:"gameoverreason"`
	Stats          Stats  `json:"stats"`
}

type Stats struct {
	Lines            int            `json:"lines"`
	PiecesPlaced     int            `json:"piecesplaced"`
	Inputs           int            `json:"inputs"`
	Holds            int            `json:"holds"`
	FinalTime        float64        `json:"finaltime"`
	Clears           map[string]int `json:"clears"`
	Garbage          GarbageStats   `json:"garbage"`
	Score            int            `json:"score"`
	Level            int            `json:"level"`
	LevelLines       int            `json:"level_lines"`
	LevelLinesNeeded int            `json:"level_lines_needed"`
	Combo            int            `json:"combo"`
	TopCombo         int            `json:"topcombo"`
	ComboPower       int            `json:"combopower"`
	B2B              int            `json:"btb"`
	TopB2B           int            `json:"topbtb"`
	B2BPower         int            `json:"btbpower"`
	TSpins           int            `json:"tspins"`
	Finesse          FinesseStats   `json:"finesse"`
	Kills            int            `json:"kills"`
}

type FinesseStats struct {
	Combo         int `json:"combo"`
	Faults        int `json:"faults"`
	PerfectPieces int `json:"perfectpieces"`
}

type GarbageStats struct {
	Sent     int `json:"sent"`
	Received int `json:"received"`
	Cleared  int `json:"cleared"`
	Attack   int `json:"attack"`
}

// Raw retains the full object for fields not yet typed.
type Options struct {
	Version        int                        `json:"version"`
	Seed           int64                      `json:"seed"`
	SeedRandom     bool                       `json:"seed_random"`
	BagType        string                     `json:"bagtype"`
	Zenith         bool                       `json:"zenith"`
	ZenithVolatile bool                       `json:"zenith_volatile"`
	ZenithMods     []string                   `json:"zenith_mods"`
	ZenithAllSpin  bool                       `json:"zenith_allspin"`
	ZenithMessy    bool                       `json:"zenith_messy"`
	ZenithExpert   bool                       `json:"zenith_expert"`
	ZenithDouble   bool                       `json:"zenith_doublehole"`
	ZenithGravity  bool                       `json:"zenith_gravity"`
	Stock          int                        `json:"stock"`
	InfiniteStock  bool                       `json:"infinite_stock"`
	TopoutIsClear  bool                       `json:"topoutisclear"`
	KickSet        string                     `json:"kickset"`
	Mission        string                     `json:"mission"`
	MissionType    string                     `json:"mission_type"`
	GameID         int64                      `json:"gameid"`
	Username       string                     `json:"username"`
	G              float64                    `json:"g"`
	GIncrease      float64                    `json:"gincrease"`
	GMargin        float64                    `json:"gmargin"`
	GravityMay20G  bool                       `json:"gravitymay20g"`
	BoardWidth     int                        `json:"boardwidth"`
	BoardHeight    int                        `json:"boardheight"`
	LockResets     int                        `json:"lockresets"`
	LockTime       float64                    `json:"locktime"`
	SpinBonuses    string                     `json:"spinbonuses"`
	ComboTable     string                     `json:"combotable"`
	GarbageBlock   string                     `json:"garbageblocking"`
	Clutch         *bool                      `json:"clutch"`
	GarbageTarget  string                     `json:"garbagetargetbonus"`
	Passthrough    string                     `json:"passthrough"`
	Handling       *Handling                  `json:"handling"`
	Allow180       *bool                      `json:"allow180"`
	AllowHardDrop  *bool                      `json:"allow_harddrop"`
	DisplayHold    *bool                      `json:"display_hold"`
	NoLockout      bool                       `json:"nolockout"`
	NoExtraWidth   bool                       `json:"noextrawidth"`
	Raw            map[string]json.RawMessage `json:"-"`
}

func (o *Options) UnmarshalJSON(b []byte) error {
	type plain Options
	var p plain
	if err := json.Unmarshal(b, &p); err != nil {
		return err
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(b, &raw); err != nil {
		return err
	}
	*o = Options(p)
	o.Raw = raw
	return nil
}

func Load(path string) (*File, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	f, err := parse(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filepath.Base(path), err)
	}
	f.Source = filepath.Base(path)
	return f, nil
}

func parse(b []byte) (*File, error) {
	var probe struct {
		Replay json.RawMessage `json:"replay"`
	}
	if err := json.Unmarshal(b, &probe); err != nil {
		return nil, err
	}
	if bytes.Contains(probe.Replay, []byte(`"rounds"`)) {
		var f File
		if err := json.Unmarshal(b, &f); err != nil {
			return nil, err
		}
		var raw struct {
			Users  []json.RawMessage `json:"users"`
			Replay struct {
				Leaderboard []json.RawMessage   `json:"leaderboard"`
				Rounds      [][]json.RawMessage `json:"rounds"`
			} `json:"replay"`
		}
		if err := json.Unmarshal(b, &raw); err != nil {
			return nil, err
		}
		var header map[string]json.RawMessage
		if err := json.Unmarshal(b, &header); err != nil {
			return nil, err
		}
		delete(header, "users")
		delete(header, "replay")
		if len(raw.Replay.Rounds) != len(f.Replay.Rounds) {
			return nil, fmt.Errorf("rounds: raw has %d, typed has %d", len(raw.Replay.Rounds), len(f.Replay.Rounds))
		}
		for i, round := range raw.Replay.Rounds {
			if len(round) != len(f.Replay.Rounds[i]) {
				return nil, fmt.Errorf("round %d: raw has %d players, typed has %d", i, len(round), len(f.Replay.Rounds[i]))
			}
		}
		f.RawHeader = header
		f.RawUsers = raw.Users
		f.RawLeaderboard = raw.Replay.Leaderboard
		f.RawRounds = raw.Replay.Rounds
		return &f, nil
	}
	return parseSingle(b)
}

// parseSingle reads a .ttr document, which stores one game instead of a list of
// rounds, and presents it as a one-round, one-player multilog.
func parseSingle(b []byte) (*File, error) {
	var doc struct {
		ID       string `json:"id"`
		Gamemode string `json:"gamemode"`
		TS       string `json:"ts"`
		Users    []User `json:"users"`
		Replay   Game   `json:"replay"`
		Version  int    `json:"version"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		return nil, fmt.Errorf("single replay: %w", err)
	}
	if len(doc.Replay.Events) == 0 {
		return parseResultExport(b)
	}
	player := Player{Active: true, Alive: true, NaturalOrder: 1, Replay: doc.Replay}
	if len(doc.Users) > 0 {
		player.ID = doc.Users[0].ID
		player.Username = doc.Users[0].Username
	}
	if player.Username == "" {
		player.Username = "player"
	}
	return &File{
		ID:       doc.ID,
		Gamemode: doc.Gamemode,
		TS:       doc.TS,
		Users:    doc.Users,
		Replay:   Data{Rounds: [][]Player{{player}}},
		Version:  doc.Version,
	}, nil
}

// parseResultExport reads a solo result export: the game body sits in "data"
// and the options only survive as the first "full" event's snapshot.
func parseResultExport(b []byte) (*File, error) {
	var doc struct {
		ShortID    string          `json:"shortid"`
		Gametype   string          `json:"gametype"`
		User       User            `json:"user"`
		EndContext json.RawMessage `json:"endcontext"`
		Data       struct {
			Frames int     `json:"frames"`
			Events []Event `json:"events"`
		} `json:"data"`
	}
	if err := json.Unmarshal(b, &doc); err != nil {
		return nil, fmt.Errorf("single replay: %w", err)
	}
	if len(doc.Data.Events) == 0 {
		return nil, fmt.Errorf("single replay: no events")
	}
	var options json.RawMessage
	var reason string
	for _, e := range doc.Data.Events {
		switch e.Type {
		case "full":
			var d struct {
				Options json.RawMessage `json:"options"`
			}
			if json.Unmarshal(e.Data, &d) == nil && len(d.Options) > 0 {
				options = d.Options
			}
		case "end":
			var d struct {
				Reason string `json:"reason"`
				Export struct {
					Options json.RawMessage `json:"options"`
				} `json:"export"`
			}
			if json.Unmarshal(e.Data, &d) == nil {
				reason = d.Reason
				if len(options) == 0 && len(d.Export.Options) > 0 {
					options = d.Export.Options
				}
			}
		}
	}
	game := Game{Frames: doc.Data.Frames, Events: doc.Data.Events}
	if len(options) > 0 {
		if err := json.Unmarshal(options, &game.Options); err != nil {
			return nil, fmt.Errorf("single replay: options: %w", err)
		}
	}
	if len(doc.EndContext) > 0 {
		game.Results.GameOverReason = reason
		if err := json.Unmarshal(doc.EndContext, &game.Results.Stats); err != nil {
			return nil, fmt.Errorf("single replay: endcontext: %w", err)
		}
	}
	player := Player{
		ID:           doc.User.ID,
		Username:     doc.User.Username,
		Active:       true,
		Alive:        true,
		NaturalOrder: 1,
		Replay:       game,
	}
	if player.Username == "" {
		player.Username = "player"
	}
	return &File{
		ID:       doc.ShortID,
		Gamemode: doc.Gametype,
		Users:    []User{doc.User},
		Replay:   Data{Rounds: [][]Player{{player}}},
		Version:  game.Options.Version,
	}, nil
}

// LoadDir reads every .ttrm and .ttr file directly inside dir, sorted by name.
func LoadDir(dir string) ([]*File, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() && isReplayName(e.Name()) {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	out := make([]*File, 0, len(names))
	var errs []error
	for _, name := range names {
		f, err := Load(filepath.Join(dir, name))
		if err != nil {
			errs = append(errs, err)
			continue
		}
		out = append(out, f)
	}
	return out, errors.Join(errs...)
}

func isReplayName(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".ttrm", ".ttr":
		return true
	}
	return false
}

// Players returns every player entry across rounds.
func (f *File) Players() []Player {
	var out []Player
	for _, round := range f.Replay.Rounds {
		out = append(out, round...)
	}
	return out
}

var knownKeys = map[string]bool{
	"moveLeft": true, "moveRight": true, "softDrop": true, "hardDrop": true,
	"rotateCW": true, "rotateCCW": true, "rotate180": true, "hold": true,
	"pause": true, "retry": true, "undo": true, "targetLeft": true,
	"targetRight": true,
}

// Validate checks the structural invariants the engine depends on. It does not
// judge whether the play itself is legal.
func (g *Game) Validate() []error {
	var errs []error
	if len(g.Events) == 0 {
		return []error{fmt.Errorf("no events")}
	}
	if g.Events[0].Type != "start" {
		errs = append(errs, fmt.Errorf("first event is %q, want start", g.Events[0].Type))
	}
	last := g.Events[len(g.Events)-1]
	prev := -1
	for i, ev := range g.Events {
		if ev.Frame < prev {
			errs = append(errs, fmt.Errorf("event %d frame %d goes backwards from %d", i, ev.Frame, prev))
		}
		prev = ev.Frame
		switch ev.Type {
		case "start", "full", "end":
		case "keydown", "keyup":
			var k KeyData
			if err := json.Unmarshal(ev.Data, &k); err != nil {
				errs = append(errs, fmt.Errorf("event %d: bad key data: %w", i, err))
			} else if !knownKeys[k.Key] {
				errs = append(errs, fmt.Errorf("event %d: unknown key %q", i, k.Key))
			}
		case "ige":
			var ige IGEData
			if err := json.Unmarshal(ev.Data, &ige); err != nil {
				errs = append(errs, fmt.Errorf("event %d: bad ige data: %w", i, err))
			}
		default:
			errs = append(errs, fmt.Errorf("event %d: unknown type %q", i, ev.Type))
		}
	}
	if g.Results.Stats.FinalTime > 0 && last.Type == "end" {
		want := int(g.Results.Stats.FinalTime / 1000 * 60)
		if diff := last.Frame - want; diff > 2 || diff < -2 {
			errs = append(errs, fmt.Errorf("end frame %d, finaltime implies %d", last.Frame, want))
		}
	}
	return errs
}
