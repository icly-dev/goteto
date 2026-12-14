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
  queue, hold state, incoming garbage, stats, attacks, and death state, plus a
  compact timeline of stats changes and attack events without board views.
- Composes new `.ttrm` replays from whole recorded rounds of loaded files
  (clone, merge, remove, replace, reorder, player swaps, leaderboard
  recalculation and edits) and dumps them back as one JSON response.
- Runs as a sequential, line-oriented stdio process with no third-party Go
  dependencies.

## Requirements

- Go 1.24 or later.

## Build

```sh
go build -o goteto ./cmd/goteto
./goteto -h
```

## Releases

Pushing a semver tag builds binaries for Linux, macOS (`darwin`), and Windows
on `amd64` and `arm64`, and attaches them to a GitHub Release with a
`checksums.txt` (SHA-256):

```sh
git tag v1.2.3
git push origin v1.2.3
```

Assets are named `goteto_<tag>_<os>_<arch>` (`.exe` on Windows), e.g.
`goteto_v1.2.3_linux_amd64`. A tag containing `-` (e.g. `v1.2.3-beta.1`) is
published as a prerelease.

## Example session

Replace the replay path and player name with values from your own replay:

```sh
REPLAY=/path/to/replay.ttrm
printf '%s\n' \
  '{"command":"hello","data":{"version":1}}' \
  "{\"command\":\"load\",\"data\":{\"path\":\"$REPLAY\"}}" \
  '{"command":"simulate","data":{"id":"r1","round":0,"player":"player-name"}}' \
  '{"command":"summary","data":{"id":"r1","player":"player-name"}}' \
  '{"command":"inspect","data":{"id":"r1","round":0,"player":"player-name","frame":0,"to":0}}' | ./goteto
```

`load` returns an in-memory ID such as `r1`. Use that ID in later requests.
Loaded files remain in memory until `unload` or EOF on stdin.

## Documentation

- [Overview](docs/overview.md) — what goteto does and does not do, how a
  session works, determinism, and architecture.
- [JSONL communication](docs/jsonl-communication.md) — the stdio protocol
  reference: framing, session lifecycle, errors, every command and its
  request/response fields, frame views, and a worked example.

In short: each request is one JSON object per stdin line
(`{"command":"load","data":{"path":"replay.ttrm"}}`), each response is one
JSON object per stdout line, and requests are handled sequentially. The
first request of a session must be `hello` negotiating protocol version
`1` (`{"command":"hello","data":{"version":1}}`); any other command sent
before a successful `hello` returns an `error` and is not executed.
`stream` is the exception to the usual one-request/one-response pattern:
it emits one `frame` response per frame, followed by a final `stream`
response. Handler errors return an `error` response and do not stop the
server.

## Repository layout

- `cmd/goteto` — JSONL stdio server and command handlers.
- `internal/engine` — deterministic replay simulation engine and frame views.
- `internal/replay` — JSON `.ttrm` and `.ttr` replay parsing and validation.
- `internal/sim` — connects recorded replay events to the engine and produces
  conformance results.
- `docs` — overview and JSONL communication documentation.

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
