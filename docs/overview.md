# Overview

goteto is an offline, deterministic engine and replay conformance toolkit
for recorded TETR.IO games. It reads JSON `.ttrm` and `.ttr` replay files,
simulates them frame by frame locally, and compares the simulated outcome
with the stats recorded in the replay.

The compiled binary is a JSONL stdio server intended to be driven by replay
analysis tooling: it loads replay files in memory and returns simulation
results, aggregate stats, and per-frame board views over stdin/stdout. It
does not play games itself, and replay files are not included in this
repository.

> goteto is an independent project. It is not affiliated with or endorsed by
> osk, TETR.IO, or Tetris Holding, LLC. TETR.IO and Tetris are trademarks of
> their respective owners.

For the wire protocol — framing, commands, and response fields — see
[JSONL communication](jsonl-communication.md).

## What it does

Given a replay file on the local filesystem, goteto can:

- Parse multi-round `.ttrm` replays and single-game `.ttr` replays into a
  common in-memory model: rounds, players, recorded events, options, and
  recorded results. A `.ttr` file is presented as a one-round, one-player
  game.
- Replay the recorded `keydown`/`keyup` and IGE events through a local Go
  engine, frame by frame, seeded and configured from the replay's own
  options.
- Verify the simulated result against the recorded ledger: pieces placed,
  lines, garbage received/sent/cleared/attack, death reason, and a diff of
  the remaining recorded stats.
- Report recorded per-round and total APM, PPS, and VS.
- Expose the simulated state at any frame: board, falling piece, queue,
  hold, incoming garbage, stats, attacks, and death state.
- Return a compact per-player timeline of changed stats and attack events
  without serializing the board on every frame.
- Compose a new multilog replay from whole recorded rounds of loaded
  `.ttrm` files (merge, remove, replace, reorder rounds; swap players
  within a round; inspect and edit the recalculated leaderboard) and
  serialize it back as a complete `.ttrm` document in one response.

## What it does not do

- It does not play games, connect to TETR.IO or any other service, or fetch
  or upload anything. Recorded input only.
- It does not accept replay data over stdin. The client passes a filesystem
  path to `load`; the goteto process must be able to read that path.
- It does not implement alternate replay codecs. Replay input is JSON
  (`.ttrm`/`.ttr`); there is no binary, msgpack, or bytecode format.
- Replay files, client bundles, and reference caches are intentionally not
  committed to this repository. Supply your own local replay files.

## Inputs and outputs

| Direction | Channel | Content |
| --- | --- | --- |
| In | stdin | One JSON request object per line (JSONL). |
| In | filesystem | Replay files, referenced by path in `load` requests. |
| Out | stdout | One JSON response object per line (JSONL). Reserved for the protocol. |
| Out | stderr | Startup usage errors and fatal server errors only. |

There are no other inputs or outputs: no sockets, no HTTP, no config files,
and no command-line options beyond `-h`/`--help`/`help`. See
[Transport and framing](jsonl-communication.md#transport-and-framing).

## How a session works

One goteto process is one stateful, sequential session:

```text
client                                   goteto
  |  {"command":"hello","data":{"version":1}}
  | ------------------------------------>  negotiate protocol version (1)
  |  {"command":"load","data":{"path":"…"}}
  | ------------------------------------>  parse replay, keep in memory, assign id (r1, r2, …)
  |  {"command":"simulate","data":{"id":"r1",…}}
  | ------------------------------------>  re-simulate and compare with recorded stats
  |  {"command":"inspect"|"stream", …}     frame-by-frame simulated state
  |  {"command":"timeline","data":{"id":"r1",…}} compact stat-change/attack timeline
  |  {"command":"summary","data":{"id":"r1"}}
  | ------------------------------------>  recorded per-round / total APM, PPS, VS
  |  {"command":"unload","data":{"id":"r1"}}
  | ------------------------------------>  drop the replay from memory
  |  closing stdin (EOF)
  | ------------------------------------>  exit
```

The commands below look at the same replay from different sides, and it
is worth keeping them apart:

- `summary` reports the **recorded** stats straight from the replay file.
  Nothing is simulated.
- `simulate` replays the recorded events through the engine and compares
  the outcome with the recorded stats. Plain field names (`pieces`,
  `lines`, `gs`, …) are the simulated values; `want_*` fields are the
  recorded ones.
- `inspect` and `stream` return the **simulated** state at individual
  frames, for tooling that renders, steps through, or diffs a game.
- `timeline` returns a **simulated** compact projection of one player's
  full round: only frames where cumulative stats changed or attacks were
  generated, without board/queue views.

The first command must be `hello` negotiating protocol version `1`; any
other command sent before a successful `hello` returns an `error` and is
not executed. Requests are handled one at a time, in the order they
arrive, and responses are written in the same order. The one exception is `stream`, which emits
one `frame` response per frame followed by a final `stream` response.
Loaded replays stay in memory under their assigned IDs (`r1`, `r2`, …)
until `unload` or EOF. Full rules are in
[JSONL communication](jsonl-communication.md).

## Determinism

A simulation is a pure function of the replay file: the events, options,
seed, and recorded timestamp in the file determine the result. The engine
has no wall clock — its frame counter is the only time — and nothing in a
simulation depends on when the request arrives or on any randomness outside
the replay. The same replay and the same request always produce the same
response.

## Architecture

| Path | Role |
| --- | --- |
| `cmd/goteto` | The stdio server: JSONL framing, command handlers, and response shapes. |
| `internal/replay` | Parsing and structural validation of JSON `.ttrm`/`.ttr` files. |
| `internal/sim` | Converts recorded events and options into engine inputs and configuration; runs whole games (`simulate`) and seekable per-frame runners (`inspect`/`stream`/`timeline`). |
| `internal/engine` | The deterministic simulation engine: board, queue, garbage, attacks, scoring, snapshots, and frame views. |
| `docs/` | This documentation. |

The engine knows nothing about replay files or stdin/stdout; `internal/sim`
is the only layer that connects recorded events to the engine, and
`cmd/goteto` is the only layer that speaks JSONL.

## Build and run

Requires Go 1.24 or later to build. There are no third-party Go
dependencies.

```sh
go build -o goteto ./cmd/goteto
./goteto          # serve on stdin/stdout until EOF
./goteto -h       # print a usage summary and exit
```

`goteto` takes no other arguments: any other argument prints usage to
stderr and exits with status 2. A minimal piped session:

```sh
printf '%s\n' \
  '{"command":"hello","data":{"version":1}}' \
  '{"command":"load","data":{"path":"/path/to/replay.ttrm"}}' \
  '{"command":"simulate","data":{"id":"r1","round":0,"player":"player-name"}}' | ./goteto
```

See the [worked example](jsonl-communication.md#worked-example) in the
JSONL communication document for requests and responses end to end.
