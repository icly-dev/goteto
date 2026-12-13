# goteto

goteto is an offline, deterministic engine and replay conformance toolkit for
recorded TETR.IO games. It reads JSON `.ttrm` and `.ttr` replay files,
simulates them frame by frame locally, and compares the simulated outcome
with the stats recorded in the replay.

The compiled binary is a JSONL stdio server intended to be driven by replay
analysis tooling: it loads replay files in memory and returns simulation
results, aggregate stats, and per-frame board views over stdin/stdout. It does
not play games itself, and replay files are not included in this repository.

> goteto is an independent project. It is not affiliated with or endorsed by
> osk, TETR.IO, or Tetris Holding, LLC. TETR.IO and Tetris are trademarks of
> their respective owners.

## Features

- Parses JSON `.ttrm` multi-round replays and single-game `.ttr` replays.
- Deterministically simulates recorded events through a local Go engine.
- Verifies simulated results against recorded pieces, lines, garbage, death
  reason, and final stats.
- Returns per-round and total recorded APM, PPS, and VS summaries.
- Exposes inspectable frame views containing the board, falling piece cells,
  queue, hold state, incoming garbage, stats, attacks, and death state.
- Runs as a sequential, line-oriented stdio process with no third-party Go
  dependencies.

## Requirements

- Go 1.24 or later.

## Build

```sh
go build -o goteto ./cmd/goteto
./goteto -h
```

## Example session

Replace the replay path and player name with values from your own replay:

```sh
REPLAY=/path/to/replay.ttrm
printf '%s\n' \
  "{\"command\":\"load\",\"data\":{\"path\":\"$REPLAY\"}}" \
  '{"command":"simulate","data":{"id":"r1","round":0,"player":"player-name"}}' \
  '{"command":"summary","data":{"id":"r1","player":"player-name"}}' \
  '{"command":"inspect","data":{"id":"r1","round":0,"player":"player-name","frame":0,"to":0}}' \
  '{"command":"shutdown","data":{}}' | ./goteto
```

`load` returns an in-memory ID such as `r1`. Use that ID in later requests.
Loaded files remain in memory until `unload`, `shutdown`, or EOF on stdin.

## Protocol

Each request is one JSON object per stdin line:

```json
{"command":"load","data":{"path":"replay.ttrm"}}
```

Each response is one JSON object per stdout line:

```json
{"command":"<response-command>","data":{}}
```

Requests are handled sequentially. `stream` is the exception to the usual
one-request/one-response pattern: it emits one `frame` response per frame,
followed by a final `stream` response. Handler errors return an `error`
response and do not stop the server.

| Command    | Request `data` | Description |
| --- | --- | --- |
| `ping`     | `{}` | Returns `pong`. |
| `load`     | `{"path":"..."}` | Loads a replay and returns its assigned ID and metadata. |
| `list`     | `{}` | Lists loaded replay files. |
| `unload`   | `{"id":"r1"}` | Removes a loaded replay from memory. |
| `simulate` | `{"id":"r1","round":0,"player":"name"}` | Simulates matching player/round games and compares them with recorded stats. `round` and `player` are optional filters. |
| `summary`  | `{"id":"r1","player":"name"}` | Returns recorded per-round and total APM, PPS, and VS. `player` is optional and may be a username or player ID. |
| `inspect`  | `{"id":"r1","round":0,"player":"name","frame":926,"to":926}` | Returns frames from `frame` through `to`, inclusive. `to` defaults to `frame`. |
| `stream`   | Same fields as `inspect` | Emits one `frame` response per frame, then a final `stream` response. Without `to`, streams through the last frame. |
| `shutdown` | `{}` | Returns `{"ok":true}` and exits. |

Rounds are zero-based, matching `round_info[].index` in the `load` response.
For `simulate`, omit `round` or `player` to include all matching active
players.

### Frame views

`inspect` and `stream` frame objects contain:

- `frame`: frame number
- `view.board`: board rows, with row 0 at the bottom
- `view.falling`: falling piece type, position, rotation, lock state, and
  absolute cell coordinates
- `view.queue`, `view.hold`, `view.has_hold`, `view.hold_locked`
- `view.incoming`: incoming garbage entries
- `view.stats`, `view.dead`, `view.death_reason`
- `attacks`: attack events occurring at that frame

## Repository layout

- `cmd/goteto` — JSONL stdio server and command handlers.
- `internal/engine` — deterministic replay simulation engine and frame views.
- `internal/replay` — JSON `.ttrm` and `.ttr` replay parsing and validation.
- `internal/sim` — connects recorded replay events to the engine and produces
  conformance results.

## Development

```sh
go build ./...
go vet ./...
go test ./...
go test -race ./internal/engine ./internal/replay ./internal/sim
```

## Scope

goteto consumes recorded replay files only. Supply your own local replay
files; `.ttrm` files, `.ttr` files, client bundles, and reference caches are
intentionally not committed to this repository.

## License

MIT — see [LICENSE](LICENSE).
