package main

import (
	"encoding/json"

	"github.com/icly-dev/goteto/internal/engine"
)

// request is one JSONL line on stdin. Data is decoded by the command handler.
type request struct {
	Command string          `json:"command"`
	Data    json.RawMessage `json:"data"`
}

// response is one JSONL line on stdout.
type response struct {
	Command string `json:"command"`
	Data    any    `json:"data"`
}

const protocolVersion = 1

type helloRequest struct {
	Version *int `json:"version"`
}

type helloResult struct {
	Version  int      `json:"version"`
	Commands []string `json:"commands"`
	Build    string   `json:"build"`
}

func decodeData[T any](raw json.RawMessage) (T, error) {
	var v T
	if len(raw) == 0 || string(raw) == "null" {
		return v, nil
	}
	if err := json.Unmarshal(raw, &v); err != nil {
		return v, err
	}
	return v, nil
}

type loadRequest struct {
	Path string `json:"path"`
}

type loadResult struct {
	ID          string      `json:"id"`
	Path        string      `json:"path"`
	File        string      `json:"file"`
	Version     int         `json:"version"`
	Gamemode    string      `json:"gamemode"`
	Timestamp   string      `json:"ts,omitempty"`
	Rounds      int         `json:"rounds"`
	Players     int         `json:"players"`
	Events      int         `json:"events"`
	FinalTime   float64     `json:"final_time_ms"`
	MissionType string      `json:"mission_type,omitempty"`
	Problems    []string    `json:"problems,omitempty"`
	RoundInfo   []roundInfo `json:"round_info"`
}

type roundInfo struct {
	Index   int          `json:"index"`
	Players []playerInfo `json:"players"`
}

type playerInfo struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Active   bool   `json:"active"`
	GameID   int64  `json:"game_id"`
	Frames   int    `json:"frames"`
	Winner   bool   `json:"winner"`
	Reason   string `json:"reason,omitempty"`
}

type describeRequest struct {
	ID string `json:"id"`
}

type listResult struct {
	Files []fileInfo `json:"files"`
}

type fileInfo struct {
	ID      string `json:"id"`
	Path    string `json:"path"`
	File    string `json:"file"`
	Rounds  int    `json:"rounds"`
	Players int    `json:"players"`
}

type unloadRequest struct {
	ID string `json:"id"`
}

type inspectRequest struct {
	ID     string `json:"id"`
	Round  int    `json:"round"`
	Player string `json:"player"`
	Frame  int    `json:"frame"`
	To     *int   `json:"to,omitempty"`
}

type frameData struct {
	Frame   int                  `json:"frame"`
	View    engine.View          `json:"view"`
	Attacks []engine.AttackEvent `json:"attacks"`
}

type inspectResult struct {
	ID        string      `json:"id"`
	File      string      `json:"file"`
	Round     int         `json:"round"`
	Player    string      `json:"player"`
	LastFrame int         `json:"last_frame"`
	Frames    []frameData `json:"frames"`
}

type streamResult struct {
	ID        string `json:"id"`
	File      string `json:"file"`
	Round     int    `json:"round"`
	Player    string `json:"player"`
	From      int    `json:"from"`
	To        int    `json:"to"`
	LastFrame int    `json:"last_frame"`
	Done      bool   `json:"done"`
}

type timelineRequest struct {
	ID     string `json:"id"`
	Round  int    `json:"round"`
	Player string `json:"player"`
}

type timelineEntry struct {
	Frame   int                  `json:"frame"`
	Stats   map[string]any       `json:"stats,omitempty"`
	Attacks []engine.AttackEvent `json:"attacks,omitempty"`
}

type timelineResult struct {
	ID        string          `json:"id"`
	File      string          `json:"file"`
	Round     int             `json:"round"`
	Player    string          `json:"player"`
	LastFrame int             `json:"last_frame"`
	Entries   []timelineEntry `json:"entries"`
}

type summaryRequest struct {
	ID     string `json:"id"`
	Player string `json:"player"`
}

type summaryResponse struct {
	ID      string          `json:"id"`
	File    string          `json:"file"`
	Players []playerSummary `json:"players"`
}

type playerSummary struct {
	ID       string         `json:"id,omitempty"`
	Username string         `json:"username"`
	Rounds   []roundSummary `json:"rounds"`
	Total    rateSummary    `json:"total"`
}

type roundSummary struct {
	Round   int     `json:"round"`
	Frames  int     `json:"frames"`
	Pieces  int     `json:"pieces"`
	Attack  int     `json:"attack"`
	Cleared int     `json:"cleared"`
	Seconds float64 `json:"seconds"`
	APM     float64 `json:"apm"`
	PPS     float64 `json:"pps"`
	VS      float64 `json:"vs"`
}

type rateSummary struct {
	Frames  int     `json:"frames"`
	Pieces  int     `json:"pieces"`
	Attack  int     `json:"attack"`
	Cleared int     `json:"cleared"`
	Seconds float64 `json:"seconds"`
	APM     float64 `json:"apm"`
	PPS     float64 `json:"pps"`
	VS      float64 `json:"vs"`
}

type simulateRequest struct {
	ID     string `json:"id"`
	Round  *int   `json:"round,omitempty"`
	Player string `json:"player"`
}

type simulateResult struct {
	File       string   `json:"file"`
	Round      int      `json:"round"`
	Player     string   `json:"player"`
	Error      string   `json:"error,omitempty"`
	Pieces     int      `json:"pieces"`
	WantPieces int      `json:"want_pieces"`
	Lines      int      `json:"lines"`
	WantLines  int      `json:"want_lines"`
	GR         int      `json:"gr"`
	WantGR     int      `json:"want_gr"`
	GS         int      `json:"gs"`
	WantGS     int      `json:"want_gs"`
	GC         int      `json:"gc"`
	GA         int      `json:"ga"`
	WantGA     int      `json:"want_ga"`
	Reason     string   `json:"reason"`
	WantReason string   `json:"want_reason"`
	Dead       bool     `json:"dead"`
	DeadFrame  int      `json:"dead_frame"`
	Frames     int      `json:"frames"`
	Early      bool     `json:"early"`
	StatDiffs  []string `json:"stat_diffs,omitempty"`
}

type simulateSummary struct {
	Players        int `json:"players"`
	Errors         int `json:"errors"`
	Dead           int `json:"dead"`
	Survived       int `json:"survived"`
	Early          int `json:"early"`
	ReasonMismatch int `json:"reason_mismatch"`
	AttackMismatch int `json:"attack_mismatch"`
	StatsMismatch  int `json:"stats_mismatch"`
}

type simulateResponse struct {
	ID      string           `json:"id"`
	File    string           `json:"file"`
	Results []simulateResult `json:"results"`
	Summary simulateSummary  `json:"summary"`
}

type createReplayRequest struct {
	ID       string `json:"id"`
	SourceID string `json:"source_id,omitempty"`
}

type mergeRoundRequest struct {
	ID       string `json:"id"`
	SourceID string `json:"source_id"`
	Round    *int   `json:"round"`
}

type removeRoundRequest struct {
	ID    string `json:"id"`
	Round *int   `json:"round"`
}

type replaceRoundRequest struct {
	ID          string `json:"id"`
	Round       *int   `json:"round"`
	SourceID    string `json:"source_id"`
	SourceRound *int   `json:"source_round"`
}

type moveRoundRequest struct {
	ID   string `json:"id"`
	From *int   `json:"from"`
	To   *int   `json:"to"`
}

type swapPlayersRequest struct {
	ID    string `json:"id"`
	Round *int   `json:"round"`
	From  *int   `json:"from"`
	To    *int   `json:"to"`
}

type showLeaderboardRequest struct {
	ID string `json:"id"`
}

type showLeaderboardResult struct {
	ID          string            `json:"id"`
	Leaderboard []json.RawMessage `json:"leaderboard"`
}

type editLeaderboardRequest struct {
	ID       string  `json:"id"`
	Player   string  `json:"player"`
	Username *string `json:"username,omitempty"`
	Wins     *int    `json:"wins,omitempty"`
	Active   *bool   `json:"active,omitempty"`
}

type dumpReplayRequest struct {
	ID string `json:"id"`
}

type dumpReplayResult struct {
	ID     string          `json:"id"`
	Replay json.RawMessage `json:"replay"`
}
