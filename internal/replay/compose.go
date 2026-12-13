package replay

import (
	"encoding/json"
	"fmt"
	"strings"
)

func (f *File) IsMultilog() bool {
	return f.RawRounds != nil && len(f.RawRounds) == len(f.Replay.Rounds)
}

func (f *File) shapeErr() error {
	if len(f.RawRounds) != len(f.Replay.Rounds) {
		return fmt.Errorf("rounds are not raw-preserved")
	}
	return nil
}

func outOfRange(what string, idx, n int, empty string) error {
	if n == 0 {
		return fmt.Errorf("%s %d out of range: %s", what, idx, empty)
	}
	return fmt.Errorf("%s %d out of range 0..%d", what, idx, n-1)
}

func decodeRawRound(raws []json.RawMessage) ([]Player, error) {
	players := make([]Player, 0, len(raws))
	for i, raw := range raws {
		var p Player
		if err := json.Unmarshal(raw, &p); err != nil {
			return nil, fmt.Errorf("player %d: %w", i, err)
		}
		players = append(players, p)
	}
	return players, nil
}

func (f *File) adoptTemplate(src *File) {
	f.ID = src.ID
	f.Gamemode = src.Gamemode
	f.TS = src.TS
	f.Version = src.Version
	f.RawHeader = make(map[string]json.RawMessage, len(src.RawHeader))
	for k, v := range src.RawHeader {
		f.RawHeader[k] = v
	}
	f.RawUsers = append([]json.RawMessage(nil), src.RawUsers...)
	f.RawLeaderboard = append([]json.RawMessage(nil), src.RawLeaderboard...)
	f.Users = append([]User(nil), src.Users...)
	f.Replay.Leaderboard = append([]LeaderboardEntry(nil), src.Replay.Leaderboard...)
}

func rawStringField(m map[string]json.RawMessage, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			var s string
			if json.Unmarshal(v, &s) == nil && s != "" {
				return s
			}
		}
	}
	return ""
}

func entryPersonID(m map[string]json.RawMessage) string {
	return rawStringField(m, "id", "_id")
}

func personKey(id, username string) string {
	if id != "" {
		return "id:" + id
	}
	return "name:" + username
}

func userKey(raw json.RawMessage) string {
	var m map[string]json.RawMessage
	if json.Unmarshal(raw, &m) != nil {
		return ""
	}
	if id := entryPersonID(m); id != "" {
		return "id:" + id
	}
	if name := rawStringField(m, "username"); name != "" {
		return "name:" + name
	}
	return ""
}

func (f *File) unionUsers(players []Player) {
	known := make(map[string]bool)
	for _, raw := range f.RawUsers {
		if k := userKey(raw); k != "" {
			known[k] = true
		}
	}
	for _, p := range players {
		k := personKey(p.ID, p.Username)
		if known[k] {
			continue
		}
		known[k] = true
		m := map[string]any{"username": p.Username}
		if p.ID != "" {
			m["id"] = p.ID
		}
		b, err := json.Marshal(m)
		if err != nil {
			continue
		}
		f.RawUsers = append(f.RawUsers, b)
		f.Users = append(f.Users, User{ID: p.ID, Username: p.Username})
	}
}

func (f *File) AppendRound(src *File, round int) error {
	if src == nil {
		return fmt.Errorf("source is not a multilog (.ttrm) replay")
	}
	if err := f.shapeErr(); err != nil {
		return err
	}
	if round < 0 || round >= len(src.Replay.Rounds) {
		return outOfRange("round", round, len(src.Replay.Rounds), "source has no rounds")
	}
	if !src.IsMultilog() {
		return fmt.Errorf("source is not a multilog (.ttrm) replay")
	}
	players, err := decodeRawRound(src.RawRounds[round])
	if err != nil {
		return err
	}
	if f.RawHeader == nil {
		f.adoptTemplate(src)
	}
	f.Replay.Rounds = append(f.Replay.Rounds, players)
	f.RawRounds = append(f.RawRounds, append([]json.RawMessage(nil), src.RawRounds[round]...))
	f.unionUsers(players)
	f.recalcLeaderboard()
	return nil
}

func (f *File) RemoveRound(round int) error {
	if err := f.shapeErr(); err != nil {
		return err
	}
	if round < 0 || round >= len(f.Replay.Rounds) {
		return outOfRange("round", round, len(f.Replay.Rounds), "no rounds")
	}
	f.Replay.Rounds = append(f.Replay.Rounds[:round], f.Replay.Rounds[round+1:]...)
	f.RawRounds = append(f.RawRounds[:round], f.RawRounds[round+1:]...)
	f.recalcLeaderboard()
	return nil
}

func (f *File) ReplaceRound(round int, src *File, srcRound int) error {
	if src == nil {
		return fmt.Errorf("source is not a multilog (.ttrm) replay")
	}
	if err := f.shapeErr(); err != nil {
		return err
	}
	if round < 0 || round >= len(f.Replay.Rounds) {
		return outOfRange("round", round, len(f.Replay.Rounds), "no rounds")
	}
	if srcRound < 0 || srcRound >= len(src.Replay.Rounds) {
		return outOfRange("source round", srcRound, len(src.Replay.Rounds), "source has no rounds")
	}
	if !src.IsMultilog() {
		return fmt.Errorf("source is not a multilog (.ttrm) replay")
	}
	players, err := decodeRawRound(src.RawRounds[srcRound])
	if err != nil {
		return err
	}
	f.Replay.Rounds[round] = players
	f.RawRounds[round] = append([]json.RawMessage(nil), src.RawRounds[srcRound]...)
	f.unionUsers(players)
	f.recalcLeaderboard()
	return nil
}

func (f *File) MoveRound(from, to int) error {
	if err := f.shapeErr(); err != nil {
		return err
	}
	n := len(f.Replay.Rounds)
	if from < 0 || from >= n {
		return outOfRange("from", from, n, "no rounds")
	}
	if to < 0 || to >= n {
		return outOfRange("to", to, n, "no rounds")
	}
	if from == to {
		return nil
	}
	players := f.Replay.Rounds[from]
	raw := f.RawRounds[from]
	f.Replay.Rounds = append(f.Replay.Rounds[:from], f.Replay.Rounds[from+1:]...)
	f.RawRounds = append(f.RawRounds[:from], f.RawRounds[from+1:]...)
	f.Replay.Rounds = insertRound(f.Replay.Rounds, to, players)
	f.RawRounds = insertRawRound(f.RawRounds, to, raw)
	return nil
}

func insertRound(rounds [][]Player, at int, round []Player) [][]Player {
	rounds = append(rounds, nil)
	copy(rounds[at+1:], rounds[at:])
	rounds[at] = round
	return rounds
}

func insertRawRound(rounds [][]json.RawMessage, at int, round []json.RawMessage) [][]json.RawMessage {
	rounds = append(rounds, nil)
	copy(rounds[at+1:], rounds[at:])
	rounds[at] = round
	return rounds
}

func (f *File) SwapPlayers(round, from, to int) error {
	if err := f.shapeErr(); err != nil {
		return err
	}
	if round < 0 || round >= len(f.Replay.Rounds) {
		return outOfRange("round", round, len(f.Replay.Rounds), "no rounds")
	}
	players := f.Replay.Rounds[round]
	if from < 0 || from >= len(players) {
		return outOfRange("from", from, len(players), "round has no players")
	}
	if to < 0 || to >= len(players) {
		return outOfRange("to", to, len(players), "round has no players")
	}
	players[from], players[to] = players[to], players[from]
	raw := f.RawRounds[round]
	raw[from], raw[to] = raw[to], raw[from]
	return nil
}

func (f *File) LeaderboardRaw() []json.RawMessage {
	out := make([]json.RawMessage, len(f.RawLeaderboard))
	copy(out, f.RawLeaderboard)
	return out
}

func decodeEntryMap(raw json.RawMessage) map[string]json.RawMessage {
	m := make(map[string]json.RawMessage)
	_ = json.Unmarshal(raw, &m)
	return m
}

func mustMarshal(v any) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}

func (f *File) syncLeaderboardTyped() {
	entries := make([]LeaderboardEntry, 0, len(f.RawLeaderboard))
	for _, raw := range f.RawLeaderboard {
		var e LeaderboardEntry
		if json.Unmarshal(raw, &e) == nil {
			entries = append(entries, e)
		}
	}
	f.Replay.Leaderboard = entries
}

func (f *File) EditLeaderboard(player string, username *string, wins *int, active *bool) error {
	if player == "" {
		return fmt.Errorf("player is required")
	}
	if username == nil && wins == nil && active == nil {
		return fmt.Errorf("no fields to update")
	}
	match := -1
	var matchID, oldUsername string
	var candidates []string
	for i, raw := range f.RawLeaderboard {
		m := decodeEntryMap(raw)
		id := entryPersonID(m)
		name := rawStringField(m, "username")
		if (id != "" && id == player) || name == player {
			match = i
			matchID, oldUsername = id, name
			candidate := id
			if candidate == "" {
				candidate = name
			}
			candidates = append(candidates, candidate)
		}
	}
	if len(candidates) != 1 {
		if len(candidates) > 1 {
			return fmt.Errorf("player %q matches %d leaderboard entries (%s), want exactly 1: select by entry id", player, len(candidates), strings.Join(candidates, ", "))
		}
		return fmt.Errorf("player %q matches %d leaderboard entries, want exactly 1", player, len(candidates))
	}
	m := decodeEntryMap(f.RawLeaderboard[match])
	if username != nil {
		m["username"] = mustMarshal(*username)
	}
	if wins != nil {
		m["wins"] = mustMarshal(*wins)
	}
	if active != nil {
		m["active"] = mustMarshal(*active)
	}
	f.RawLeaderboard[match] = mustMarshal(m)
	if username != nil {
		for i, raw := range f.RawUsers {
			um := decodeEntryMap(raw)
			uid := entryPersonID(um)
			uname := rawStringField(um, "username")
			if (matchID != "" && uid == matchID) || (matchID == "" && uname == oldUsername) {
				um["username"] = mustMarshal(*username)
				f.RawUsers[i] = mustMarshal(um)
				if i < len(f.Users) {
					f.Users[i].Username = *username
				}
			}
		}
	}
	f.syncLeaderboardTyped()
	return nil
}

type leaderboardAgg struct {
	id, username string
	active       bool
	frames       int
	attack       int
	pieces       int
	cleared      int
	sent         int
	received     int
	wins         int
	btb          int
}

func (f *File) recalcLeaderboard() {
	aggs := make(map[string]*leaderboardAgg)
	var order []string
	for _, round := range f.Replay.Rounds {
		for _, p := range round {
			k := personKey(p.ID, p.Username)
			a, ok := aggs[k]
			if !ok {
				a = &leaderboardAgg{id: p.ID, username: p.Username, active: p.Active}
				aggs[k] = a
				order = append(order, k)
			}
			st := p.Replay.Results.Stats
			a.frames += p.Replay.Frames
			a.attack += st.Garbage.Attack
			a.pieces += st.PiecesPlaced
			a.cleared += st.Garbage.Cleared
			a.sent += st.Garbage.Sent
			a.received += st.Garbage.Received
			a.btb += st.B2B
			if p.Replay.Results.GameOverReason == "winner" {
				a.wins++
			}
		}
	}
	existing := make(map[string]map[string]json.RawMessage)
	for _, raw := range f.RawLeaderboard {
		m := decodeEntryMap(raw)
		var k string
		if id := entryPersonID(m); id != "" {
			k = "id:" + id
		} else if name := rawStringField(m, "username"); name != "" {
			k = "name:" + name
		}
		if k != "" {
			if _, dup := existing[k]; !dup {
				existing[k] = m
			}
		}
	}
	out := make([]json.RawMessage, 0, len(order))
	used := make(map[string]bool)
	appendEntry := func(k string, m map[string]json.RawMessage) {
		a := aggs[k]
		stats := decodeEntryMap(m["stats"])
		apm, pps, vs := 0.0, 0.0, 0.0
		if a.frames > 0 {
			apm = float64(a.attack) * 3600 / float64(a.frames)
			pps = float64(a.pieces) * 60 / float64(a.frames)
			vs = float64(a.attack+a.cleared) * 6000 / float64(a.frames)
		}
		stats["apm"] = mustMarshal(apm)
		stats["pps"] = mustMarshal(pps)
		stats["vsscore"] = mustMarshal(vs)
		stats["garbagesent"] = mustMarshal(a.sent)
		stats["garbagereceived"] = mustMarshal(a.received)
		// Recorded 1v1 leaderboard kills equal rounds won, not the per-round stats.kills ledger.
		stats["kills"] = mustMarshal(a.wins)
		stats["btb"] = mustMarshal(a.btb)
		stats["rank"] = mustMarshal(len(f.Replay.Rounds))
		m["wins"] = mustMarshal(a.wins)
		m["stats"] = mustMarshal(stats)
		out = append(out, mustMarshal(m))
		used[k] = true
	}
	for _, raw := range f.RawLeaderboard {
		m := decodeEntryMap(raw)
		var k string
		if id := entryPersonID(m); id != "" {
			k = "id:" + id
		} else if name := rawStringField(m, "username"); name != "" {
			k = "name:" + name
		}
		if k != "" && !used[k] {
			if _, ok := aggs[k]; ok {
				if em, ok2 := existing[k]; ok2 {
					appendEntry(k, em)
				}
			}
		}
	}
	for _, k := range order {
		if used[k] {
			continue
		}
		a := aggs[k]
		stats := map[string]json.RawMessage{
			"apm":                  mustMarshal(0),
			"pps":                  mustMarshal(0),
			"vsscore":              mustMarshal(0),
			"garbagesent":          mustMarshal(a.sent),
			"garbagereceived":      mustMarshal(a.received),
			"kills":                mustMarshal(a.wins),
			"altitude":             mustMarshal(0),
			"rank":                 mustMarshal(len(f.Replay.Rounds)),
			"targetingfactor":      mustMarshal(0),
			"targetinggrace":       mustMarshal(0),
			"btb":                  mustMarshal(a.btb),
			"revives":              mustMarshal(0),
			"escapeartist":         mustMarshal(nil),
			"blockrationing_app":   mustMarshal(nil),
			"blockrationing_final": mustMarshal(nil),
		}
		m := map[string]json.RawMessage{
			"username":     mustMarshal(a.username),
			"active":       mustMarshal(a.active),
			"naturalorder": mustMarshal(0),
			"shadows":      mustMarshal([]any{}),
			"shadowedBy":   mustMarshal([]any{nil, nil}),
			"wins":         mustMarshal(a.wins),
			"stats":        mustMarshal(stats),
		}
		if a.id != "" {
			m["id"] = mustMarshal(a.id)
		}
		appendEntry(k, m)
	}
	f.RawLeaderboard = out
	f.syncLeaderboardTyped()
}

func (f *File) Dump() ([]byte, error) {
	if len(f.Replay.Rounds) == 0 {
		return nil, fmt.Errorf("no rounds to dump")
	}
	if !f.IsMultilog() {
		return nil, fmt.Errorf("not a multilog (.ttrm) replay")
	}
	if f.RawHeader == nil {
		return nil, fmt.Errorf("no template")
	}
	doc := make(map[string]json.RawMessage, len(f.RawHeader)+2)
	for k, v := range f.RawHeader {
		doc[k] = v
	}
	users := f.RawUsers
	if users == nil {
		users = []json.RawMessage{}
	}
	leaderboard := f.RawLeaderboard
	if leaderboard == nil {
		leaderboard = []json.RawMessage{}
	}
	doc["users"] = mustMarshal(users)
	doc["replay"] = mustMarshal(map[string]json.RawMessage{
		"leaderboard": mustMarshal(leaderboard),
		"rounds":      mustMarshal(f.RawRounds),
	})
	return json.Marshal(doc)
}
