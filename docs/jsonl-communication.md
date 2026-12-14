# JSONL communication

The goteto binary is a JSONL stdio server. One process carries one session:
the client writes one JSON object per line to the process's stdin and reads
one JSON object per line from its stdout. This document is the protocol
reference for that exchange. For what goteto is and why it exists, see
[Overview](overview.md).

## Transport and framing

- **Process.** Launch the compiled binary with no arguments
  (`./goteto`). It reads stdin and writes stdout until stdin reaches EOF
  or a fatal error occurs (below).
  - `./goteto -h`, `--help`, or `help` (as the sole argument) prints a
    usage summary to stdout and exits `0` without reading stdin.
  - Any other argument, or more than one argument, prints usage to stderr
    and exits `2`.
- **Framing.** UTF-8 JSON, one object per line, lines terminated by `\n`.
  There are no headers, length prefixes, or message boundaries beyond the
  newline. Carriage returns before the newline (`\r\n`) are tolerated on
  input.
- **Blank lines** (empty or whitespace-only) are ignored and produce no
  response.
- **Line limit.** A single request line may be at most 1 MiB. A longer line
  is not reported on stdout: the server exits `1`, printing
  `goteto: bufio.Scanner: token too long` to stderr. Do not send requests
  approaching the limit; if a path or player name is that long, something
  is wrong upstream.
- **Stdout is protocol only.** In server mode, everything on stdout is a
  response line. Diagnostics go to stderr (startup errors, fatal errors).
  A client must not expect logs or progress output on stdout.
- **Order.** Requests are handled sequentially, one at a time, and
  responses are written in request order. There are no request IDs, so a
  client correlates responses to requests purely by position. Pipelining
  is allowed — several requests can be written before reading responses —
  but a multi-response command (`stream`) occupies the response stream
  until its final `stream` response has been read.
- **Concurrency.** The server is single-threaded per process. For
  concurrent clients, run one goteto process per client and give each its
  own stdin/stdout pipes.

## Envelope

Every request and response is a JSON object with the same two fields:

```json
{"command":"load","data":{"path":"replay.ttrm"}}
{"command":"load","data":{"id":"r1", "...": "..."}}
```

| Field | Type | Meaning |
| --- | --- | --- |
| `command` | string | Request: the command to run. Response: the command that produced it (see the mapping below). |
| `data` | object | Request: command arguments, decoded by that command's handler. Response: the command's result. |

Request-side rules:

- `data` may be omitted or `null`; it is then treated as an empty object
  (all fields zero-valued), which is an error for commands that require
  fields, such as `load` without a `path`.
- `hello` must be the first command of a session and negotiates the
  protocol version; see [Protocol version](#protocol-version).
- `ping` and `list` ignore `data` entirely.
- Unknown fields, in the envelope or inside `data`, are ignored rather
  than rejected. Clients should therefore not rely on a typo'd field name
  producing an error — verify by checking the response.

Response `command` values: most commands echo their own name. The
exceptions are `ping`, which answers `pong`, and `stream`, which answers
`frame` once per frame and then `stream` once.

| Request | Response(s) |
| --- | --- |
| `hello` | `hello` |
| `ping` | `pong` |
| `load` | `load` |
| `list` | `list` |
| `describe` | `describe` |
| `unload` | `unload` |
| `simulate` | `simulate` |
| `summary` | `summary` |
| `create_replay` | `create_replay` |
| `merge_round` | `merge_round` |
| `remove_round` | `remove_round` |
| `replace_round` | `replace_round` |
| `move_round` | `move_round` |
| `swap_players` | `swap_players` |
| `show_leaderboard` | `show_leaderboard` |
| `edit_leaderboard` | `edit_leaderboard` |
| `dump_replay` | `dump_replay` |
| `inspect` | `inspect` |
| `stream` | `frame` × N, then `stream` |
| `timeline` | `timeline` |
| any failure | `error` |

Response `data` shapes are specified per command below. Two general
points:

- Fields documented as *omitted* are absent from the JSON object (Go's
  `omitempty`), not present with a `null` value: for example `ts`,
  `mission_type`, and `problems` in a `load` response, `error` and
  `stat_diffs` in a `simulate` result, and `falling` in a frame view with
  no falling piece.
- Array fields are generally `[]` rather than `null` when empty
  (`files`, `results`, `frames`, `attacks`, `entries`), with exceptions:
  `queue` and `incoming` are `null` when empty in frame views, and `stats`
  and `attacks` are omitted when empty in `timeline` entries. Clients
  decoding into typed slices should accept both.

## Protocol version

The protocol version is the integer `1`, the only version this server
speaks. It is negotiated once per session by a `hello` handshake; the
`{command, data}` envelope is unchanged and carries no per-message version
field.

```json
{"command":"hello","data":{"version":1}}
{"command":"hello","data":{"version":1,"commands":["hello","ping","load","list","describe","unload","inspect","stream","timeline","simulate","summary","create_replay","merge_round","remove_round","replace_round","move_round","swap_players","show_leaderboard","edit_leaderboard","dump_replay"],"build":"<rev>"}}
```

- A session starts unnegotiated. Until a `hello` succeeds, every other
  command — including `ping` and unknown commands — returns an `error`
  response, is not executed, and does not end the session.
- `hello` requires `data.version` to be present and equal to `1`. An
  omitted or `null` `data`, an omitted `version`, `0`, a negative number, a
  version greater than `1`, or a non-integer `version` is an `error`
  response, and the session remains unnegotiated, so the client may retry
  with a supported version.
- A successful `hello` answers `hello` with
  `{"version": 1, "commands": [...], "build": "..."}` — the version, the
  command names this build supports, and a build identifier (short VCS
  revision or module version, possibly empty) — and unlocks
  all other commands. Repeating `hello` with `1` succeeds again; repeating
  it with an unsupported version is an `error` but does not tear down the
  already-negotiated session.
- This `version` is the protocol version. It is distinct from the
  `version` field of a `load` response, which is the replay format version.
- Blank and undecodable lines are handled as before (see
  [Errors](#errors)); they do not negotiate the protocol.

## Session lifecycle and state

- A session starts unnegotiated: the first command must be a successful
  `hello` (see [Protocol version](#protocol-version)).
- Loaded replays are held in memory only, keyed by the ID returned from
  `load`. IDs are `r1`, `r2`, …, assigned in order of **successful** loads
  (a failed `load` consumes no ID), and never reused within a process even
  after `unload`. Loading the same path twice creates two independent
  entries with different IDs.
- `load`'s `path` is a filesystem path read by the goteto process itself
  (relative to its working directory, or absolute). Replay data is never
  sent over stdin.
- A **composed replay** created by `create_replay` is registered under the
  caller-chosen `id` exactly like a loaded file, so `list`, `simulate`,
  `summary`, `inspect`, `stream`, `timeline`, `dump_replay`, and `unload`
  all accept it. Created IDs must be unique in the session; a later `load` skips any
  `r<N>` ID already taken by a created replay. Only created replays are
  mutable: `merge_round`, `remove_round`, `replace_round`, `move_round`,
  `swap_players`, and `edit_leaderboard` refuse a plainly loaded file.
  Round-changing commands invalidate the target's cached runners;
  `edit_leaderboard` does not. Composed rounds are whole rounds copied
  verbatim from loaded `.ttrm` (multilog) files; `.ttr` single-game files
  cannot contribute rounds.
- `unload` removes an entry; EOF ends the process and discards all state.
  EOF exits `0` silently — no final response is written.
- `inspect`/`stream`/`timeline` runners are cached per loaded file, round, and
  player, and can seek backwards and forwards. Repeated and out-of-order
  frame requests for the same player/round are fine. `simulate` always
  runs fresh and does not disturb runner positions.

## Errors

A handler failure produces one error response and does not stop the server;
the next request is processed normally:

```json
{"command":"error","data":{"request":"bogus","message":"unknown command \"bogus\""}}
```

| `data` field | Meaning |
| --- | --- |
| `request` | The `command` of the failed request. Empty string `""` if the line could not be decoded as a request object at all. |
| `message` | Human-readable description, prefixed with the command where applicable (e.g. `"load: path is required"`, `"inspect: round 9 out of range 0..0"`, `"merge_round: source_id is required"`). |

Clients should branch on `command`/`request`, not parse `message` text —
wording is diagnostic, not contractual.

Failures that **do** terminate the session end it without an `error`
response: an over-limit input line, a failed write to stdout, or an stdin
read error. The server prints `goteto: <error>` to stderr and exits `1`.
Clients should treat stdout EOF as end-of-session in all cases and check
the exit status if the session did not end via stdin EOF.

One more distinction: `simulate` reports per-player failures (unsupported
options, a recovered internal panic) in each result's `error` field inside
an otherwise successful `simulate` response, not as a top-level `error`
response. See [`simulate`](#simulate).

## Commands

| Command | Purpose |
| --- | --- |
| `hello` | Negotiate the protocol version (integer `1`). Must be the first command. |
| `ping` | Liveness check. Always answers `pong` with empty data. |
| `load` | Parse a replay file, keep it in memory, return its ID and metadata. |
| `list` | List currently loaded files. |
| `describe` | Re-read one file's load-style metadata, including per-round participants and winners. |
| `unload` | Remove a loaded file from memory. |
| `create_replay` | Start a composed replay buffer, optionally cloned from a loaded file. |
| `merge_round` | Append one whole round from a loaded `.ttrm` to a composed replay. |
| `remove_round` | Drop one round from a composed replay. |
| `replace_round` | Replace one round in a composed replay with a round from a loaded `.ttrm`. |
| `move_round` | Reorder rounds in a composed replay. |
| `swap_players` | Swap two players' positions within one round of a composed replay. |
| `show_leaderboard` | Return a file's leaderboard entries verbatim. |
| `edit_leaderboard` | Patch one leaderboard entry of a composed replay. |
| `dump_replay` | Serialize a replay as a complete `.ttrm` document in the response. |
| `simulate` | Re-simulate games and compare against the recorded stats. |
| `summary` | Recorded per-round and total APM/PPS/VS (no simulation). |
| `inspect` | Simulated state for a range of frames, in one response. |
| `stream` | Simulated state streamed one `frame` response per frame. |
| `timeline` | Compact simulated stat-change and attack timeline for one player's round. |

Rounds are zero-based everywhere and match `round_info[].index` in the
`load` response. "Player" selection differs per command and is spelled out
in each section: `simulate` and `summary` accept filters (and, for
`summary` only, a player ID), while `inspect`/`stream`/`timeline` select
exactly one player by username.

### `hello`

Negotiates the protocol version. Must be the first command of a session;
see [Protocol version](#protocol-version) for the full rules.

Request data:

| Field | Type | Required | Meaning |
| --- | --- | --- | --- |
| `version` | int | yes | Protocol version. Must be `1`; any other value, or an omitted `version`, is an `error` response. |

Response `data` is `{"version": 1, "commands": [...], "build": "..."}`:
`commands` lists every command name this build supports (check it before
sending a newer command), and `build` is a short VCS revision or module
version, possibly empty.

```json
{"command":"hello","data":{"version":1}}
{"command":"hello","data":{"version":1,"commands":["hello","ping","load","list","describe","unload","inspect","stream","timeline","simulate","summary","create_replay","merge_round","remove_round","replace_round","move_round","swap_players","show_leaderboard","edit_leaderboard","dump_replay"],"build":"<rev>"}}
```

### `ping`

Requires a prior successful `hello`.

Request data: none (ignored).

```json
{"command":"ping","data":{}}
{"command":"pong","data":{}}
```

### `load`

Loads the JSON replay at `path` (`.ttrm` multilog or `.ttr` single game)
and assigns it the next ID. `path` is required; surrounding whitespace is
trimmed. Loading a missing or unparseable file is an `error` response and
consumes no ID.

Response `data`:

| Field | Type | Meaning |
| --- | --- | --- |
| `id` | string | Assigned in-memory ID (`r1`, `r2`, …) for all later requests. |
| `path` | string | Path as supplied (after trimming). |
| `file` | string | Basename of the path. |
| `version` | int | Replay format version. |
| `gamemode` | string | Gamemode from the replay. |
| `ts` | string | Replay timestamp. Omitted if empty. |
| `rounds` | int | Number of rounds. |
| `players` | int | Total player entries across all rounds (not unique users). |
| `events` | int | Total recorded events across all players. |
| `final_time_ms` | number | Maximum recorded `finaltime` across players, in milliseconds. |
| `mission_type` | string | From the first player of the first round. Omitted if empty. |
| `problems` | string[] | Structural validation problems, each prefixed `"<username>: "`. Omitted if none. |
| `round_info` | object[] | One entry per round: `{"index": int, "players": [{"id": string, "username": string, "active": bool, "game_id": int, "frames": int, "winner": bool, "reason": string}]}`. `frames` is that player's recorded frame count (last frame). `winner` is `true` exactly when the player's recorded `gameoverreason` is `"winner"` (the round's winner; exactly one per recorded round in 1v1). `reason` is that recorded game-over reason (e.g. `"garbagesmash"`, `"topout"`), omitted when the replay records none. Players are in recorded array order. |

Example:

```json
{"command":"load","data":{"path":"/replays/test.ttr"}}
{"command":"load","data":{"id":"r1","path":"/replays/test.ttr","file":"test.ttr","version":1,"gamemode":"versus","ts":"2025-01-01T00:00:00Z","rounds":1,"players":1,"events":3,"final_time_ms":0,"round_info":[{"index":0,"players":[{"id":"u1","username":"alice","active":true,"game_id":0,"frames":5,"winner":false}]}]}}
```

### `list`

Request data: none (ignored). Response `data` is `{"files": [...]}`,
sorted by ID, where each entry is
`{"id": string, "path": string, "file": string, "rounds": int, "players": int}`
with the same meanings as in `load`. `files` is `[]` when nothing is
loaded.

### `describe`

Request data: `{"id": string}` (required, must be a loaded or composed
ID). Response `data` is the same shape as the `load` response, re-read
from the file's current in-memory state — including `round_info` with
each round's players in order and each player's recorded `winner`/
`reason`. This is the way to check who took part in each round and who
won it (the `winner: true` player in each round), including for a
composed buffer after merges/swaps, without dumping it.

```json
{"command":"describe","data":{"id":"custom_1"}}
```

### `unload`

Request data: `{"id": string}` (required, must be a loaded ID).

```json
{"command":"unload","data":{"id":"r1"}}
{"command":"unload","data":{"id":"r1","unloaded":true}}
```

An unknown ID is an `error` response. Unloading discards the file and its
cached runners; the ID is not reused.

### Composing a replay

`create_replay` through `dump_replay` assemble a new multilog replay from
whole rounds of already-loaded `.ttrm` files, entirely in memory. Nothing
is generated or played: rounds are copied verbatim, so each round keeps its
own seed, options, events, and recorded stats, and garbage routing inside
a round is unchanged. Top-level fields (`id`, `gamemode`, `ts`, `version`)
and the initial `users` and `leaderboard` come verbatim from the first
source a round is taken from (the clone source, for a cloned buffer).
Persons appearing in merged rounds but missing from `users` are appended
with their recorded `id`/`username`; persons are never matched or renamed
by array position — the same person can sit at index 0 in one recorded
round and index 1 in the next.

Whenever rounds are added, removed, or replaced, the leaderboard is
**recalculated** from the buffer's current rounds: per person, `wins`
counts rounds whose recorded `gameoverreason` is `"winner"`, and
`garbagesent`/`garbagereceived`/`btb`/`rank` plus
`apm`/`pps`/`vsscore` are recomputed from the summed recorded stats
(`apm = attack·3600/frames`, `pps = pieces·60/frames`,
`vsscore = (attack+cleared)·6000/frames`, frames summed over that person's
rounds; `rank` is the buffer's round count). `kills` mirrors `wins`:
in recorded 1v1 multilogs the leaderboard's kills equal rounds won, which
differs from the per-round `stats.kills` ledger. Entries for persons no longer
in any round drop out; new persons get synthesized entries. Other recorded
entry fields (`active`, `targetingfactor`, `stats.altitude`, …) carry over
from the adopted entry. `edit_leaderboard` patches therefore persist only
until the next round change recalculates `wins` and `stats` again; a
`username` patch is never overwritten by recalculation.

All index fields of the compose commands (`round`, `source_round`,
`from`, `to`) are **required**: omitting one is an `error` response
(`"<command>: round is required"`, etc.), never a silent default.
`merge_round` and `replace_round` likewise require `source_id`.

### `create_replay`

Starts an empty composed buffer under a caller-chosen `id` (required,
non-empty, not already in use). With `source_id`, the buffer is cloned
from an already-loaded file: all of its rounds and its top-level template
are copied, and the source file is left untouched. Without `source_id`
the buffer starts empty and adopts its template from the first
`merge_round` source. The response uses the `load` response shape
(`loadInfo`), with `path` empty and `file` equal to the chosen `id`.

```json
{"command":"create_replay","data":{"id":"custom_1"}}
{"command":"create_replay","data":{"id":"custom_1","source_id":"r1"}}
```

### `merge_round`

Appends round `round` (zero-based) of the loaded file `source_id` to the
composed replay `id`. The source must be a `.ttrm` multilog; a `.ttr`
source, an unknown ID, or an out-of-range round is an `error` response.
No player selection is involved: the whole round, all players included,
is copied. The response is the updated `load` response shape.

```json
{"command":"merge_round","data":{"id":"custom_1","source_id":"r1","round":2}}
```

### `remove_round` / `replace_round` / `move_round` / `swap_players`

Round-level edits on a composed replay, each answering with the updated
`load` response shape. Out-of-range indices are `error` responses.

| Command | Request fields | Meaning |
| --- | --- | --- |
| `remove_round` | `id`, `round` | Drop round `round`. |
| `replace_round` | `id`, `round`, `source_id`, `source_round` | Substitute the round `source_round` of loaded `source_id` for round `round`, copied whole like `merge_round`. The template stays the buffer's own. |
| `move_round` | `id`, `from`, `to` | Move the round at `from` to position `to` (remove-then-insert). |
| `swap_players` | `id`, `round`, `from`, `to` | Swap the players at positions `from` and `to` within round `round` — for example to bring the subject player in a round where they were recorded second to index 0. Player objects are otherwise unchanged; per-round identity in goteto is by username/`gameid`, never position. |

```json
{"command":"remove_round","data":{"id":"custom_1","round":0}}
{"command":"replace_round","data":{"id":"custom_1","round":0,"source_id":"r2","source_round":2}}
{"command":"move_round","data":{"id":"custom_1","from":2,"to":0}}
{"command":"swap_players","data":{"id":"custom_1","round":1,"from":1,"to":0}}
```

### `show_leaderboard`

Request data: `{"id": string}` (any loaded or composed file). Response
`data` is `{"id": string, "leaderboard": [<entry>, …]}` with the entries
exactly as stored — raw objects including fields goteto does not type
(`active`, `naturalorder`, `shadows`, `shadowedBy`, and the full `stats`
object). For a composed replay this is the recalculated leaderboard; for a
loaded file it is the recorded one. `[]` when there is none.

### `edit_leaderboard`

Patches one entry of a composed replay's leaderboard and answers with the
updated `show_leaderboard` shape.

| Field | Type | Required | Meaning |
| --- | --- | --- | --- |
| `id` | string | yes | Composed replay ID. |
| `player` | string | yes | Selects the entry whose entry `id` (the person's user id, as in `users[]`) **or** whose current `username` equals it. Must match exactly one entry, otherwise an `error` response. |
| `username` | string | no | New entry username. Also renames the matching `users[]` entry (same person id); round player names are not touched. |
| `wins` | int | no | New `wins` value. |
| `active` | bool | no | New `active` value. |

At least one of `username`/`wins`/`active` must be present. This is the
manual counterpart to recalculation: for example, rename the subject
player to `player` and everyone else to `opponent` across a merged
multi-match compilation. Note a later round change recalculates `wins`
and `stats` (but never `username`) from the recorded rounds.

```json
{"command":"edit_leaderboard","data":{"id":"custom_1","player":"alice","username":"player"}}
{"command":"edit_leaderboard","data":{"id":"custom_1","player":"u2","wins":3}}
```

### `dump_replay`

Serializes the replay `id` as a complete `.ttrm` multilog document.
Response `data` is `{"id": string, "replay": <document>}`, where
`<document>` is the full file object (`id`, `gamemode`, `ts`, `users`,
`version`, `replay.leaderboard`, `replay.rounds`) — write the `replay`
value to a `.ttrm` file to keep it. Round objects are emitted verbatim as
recorded (in their current buffer order); a dumped file loads and
simulates exactly like its source rounds. Dumping a `.ttr` single-game
file or a composed buffer with no rounds is an `error` response. Note the
response is a single JSONL line and can be several megabytes for a full
match; there is no server-side size limit on output, but the client's
line reader must cope.

```json
{"command":"dump_replay","data":{"id":"custom_1"}}
{"command":"dump_replay","data":{"id":"custom_1","replay":{"id":null,"gamemode":null,"ts":"…","users":[…],"version":1,"replay":{"leaderboard":[…],"rounds":[[…]]}}}}
```

### `simulate`

Re-simulates every active player matching the filters, from frame 0 to the
end of their recorded game, and compares each outcome with the recorded
stats.

Request data:

| Field | Type | Required | Meaning |
| --- | --- | --- | --- |
| `id` | string | yes | Loaded replay ID. |
| `round` | int | no | Only this zero-based round. **Omit** for all rounds — note `round: 0` is a real filter meaning round 0, while an absent (or `null`) `round` means all rounds. |
| `player` | string | no | Only the player with this exact username. Omit or `""` for all active players. A username that matches nobody is not an error: it yields empty `results`. |

Response `data`: `{"id": string, "file": string, "results": simulateResult[], "summary": simulateSummary}`.
`id` is the requested file/buffer ID; `file` is its loaded path (`""` for a composed buffer). Each result compares one simulated game
(plain names) with its recorded counterpart (`want_*` names):

| Field | Meaning |
| --- | --- |
| `file`, `round`, `player` | Loaded path, zero-based round, username. |
| `error` | Simulation failure for this player (see [Errors](#errors)). Omitted when the simulation ran. Errored results are excluded from the `dead`/`survived` and mismatch counts below. |
| `pieces` / `want_pieces` | Simulated / recorded pieces placed. |
| `lines` / `want_lines` | Simulated / recorded lines cleared. |
| `gr` / `want_gr` | Garbage received. |
| `gs` / `want_gs` | Garbage sent. |
| `gc` | Garbage cleared (simulated only; there is no `want_gc` field — compare via `stat_diffs`). |
| `ga` / `want_ga` | Garbage attack. |
| `reason` / `want_reason` | Simulated / recorded death reason (`""` when the player did not die). |
| `dead`, `dead_frame` | Whether the simulated player died, and at which frame (`0` if it never did). |
| `frames` | Recorded frame count for this player. |
| `early` | `dead && dead_frame < frames - 10`: the simulated player died well before the recorded game ended. |
| `stat_diffs` | `"name=got/want"` strings for every compared stat that differs, e.g. `"level=1/0"`. Omitted when the compared stats all match. Covers score, level, combo/B2B power and tops, T-spins, kills, garbage sent/received/cleared, all clear-type counts, and finesse counts. |

`summary` counts over the results: `players` (all results, including
errored), `errors`, `dead`, `survived`, `early`, `reason_mismatch`
(dead simulated players whose reason differs from `want_reason`),
`attack_mismatch` (`ga != want_ga`), and `stats_mismatch` (results with a
non-empty `stat_diffs`).

Example:

```json
{"command":"simulate","data":{"id":"r1","round":0,"player":"alice"}}
{"command":"simulate","data":{"file":"/replays/test.ttr","results":[{"file":"/replays/test.ttr","round":0,"player":"alice","pieces":0,"want_pieces":0,"lines":0,"want_lines":0,"gr":0,"want_gr":0,"gs":0,"want_gs":0,"gc":0,"ga":0,"want_ga":0,"reason":"","want_reason":"","dead":false,"dead_frame":0,"frames":5,"early":false,"stat_diffs":["level=1/0","level_lines_needed=1/0"]}],"summary":{"players":1,"errors":0,"dead":0,"survived":1,"early":0,"reason_mismatch":0,"attack_mismatch":0,"stats_mismatch":1}}}
```

### `summary`

Returns **recorded** statistics — read from the replay file, not simulated.
Only active players are included.

Request data:

| Field | Type | Required | Meaning |
| --- | --- | --- | --- |
| `id` | string | yes | Loaded replay ID. |
| `player` | string | no | One player, matched by username **or** player ID. Omit for all active players. No match is an `error` response (`"summary: no active stats for player \"…\""`), unlike `simulate`. |

Response `data`: `{"id": string, "file": string, "players": playerSummary[]}`, grouped
by player (player ID, falling back to username) in first-appearance order.
Each `playerSummary` is
`{"id": string, "username": string, "rounds": roundSummary[], "total": rateSummary}`
(`id` omitted if the replay has none). `roundSummary` and `rateSummary`
carry `frames`, `pieces`, `attack`, and `cleared` counts — `round` is
additionally present on per-round entries — plus four derived rates
computed from the recorded counts at 60 frames per second:

| Field | Formula |
| --- | --- |
| `seconds` | `frames / 60` |
| `apm` | `attack × 3600 / frames` |
| `pps` | `pieces × 60 / frames` |
| `vs` | `(attack + cleared) × 6000 / frames` |

If `frames` is `0`, all four rates are `0`. `total` sums the counts over
the player's rounds and applies the same formulas to the totals (it is not
an average of per-round rates).

### `inspect`

Returns simulated frame views for one player in one round, for the
inclusive frame range `frame..to`.

Request data:

| Field | Type | Required/default | Meaning |
| --- | --- | --- | --- |
| `id` | string | required | Loaded replay ID. |
| `round` | int | default `0` | Zero-based round. Out of range is an error. |
| `player` | string | see below | Username (not player ID). May be omitted/`""` **only** if the round has exactly one active player; otherwise an error. An inactive or absent username is an error. |
| `frame` | int | default `0` | First frame to return. |
| `to` | int | default = `frame` | Last frame, inclusive. If present it must satisfy `frame <= to <= last_frame`. |

The range must lie within `0..last_frame` (the player's recorded frame
count); anything else is an `error` response naming the offending range.

Response `data`:
`{"id": string, "file": string, "round": int, "player": string, "last_frame": int, "frames": frameData[]}`,
where `id` is the requested file/buffer ID, `file` is its loaded path
(`""` for a composed buffer), `round`/`player` are the resolved round
and username, and `last_frame` is the player's final frame. Each
`frameData` is `{"frame": int, "view": view, "attacks": attackEvent[]}`;
`attacks` is `[]` for frames with no attacks. See
[Frame views](#frame-views).

### `stream`

The streaming form of `inspect`: same request fields and player/round
rules, but defaults and output differ.

- `to` omitted, `null`, **or negative** means "through `last_frame`". (In
  `inspect`, a `to` below `frame` is an error; in `stream` a negative `to`
  is treated as omitted. A non-negative `to` still must satisfy
  `frame <= to <= last_frame`.)
- The response is one `{"command":"frame","data":frameData}` per frame in
  the inclusive range, followed by one final response:
  `{"command":"stream","data":{"id": string, "file": string, "round": int, "player": string, "from": int, "to": int, "last_frame": int, "done": true}}`
  (`id`/`file` as in `inspect`).
- Validation happens before the first `frame` response, so a bad range is
  a single `error` response with no preceding frames. If the runner stops
  mid-stream, an `error` response follows the frames already sent and no
  final `stream` response is emitted.

Clients must keep reading `frame` responses until the `stream` response
(with `"done": true`) arrives before attributing later responses to later
requests.

### `timeline`

Returns a compact simulation timeline for one player in one round over
every frame from `0` through `last_frame`. It is the analysis-oriented
projection of `inspect`: only frames where the cumulative stats changed or
attacks were generated produce an entry, and entries never include board,
falling-piece, queue, hold, incoming, or death views.

Request data:

| Field | Type | Required/default | Meaning |
| --- | --- | --- | --- |
| `id` | string | required | Loaded replay ID. |
| `round` | int | default `0` | Zero-based round. Out of range is an error. |
| `player` | string | see below | Username (not player ID). May be omitted/`""` **only** if the round has exactly one active player; otherwise an error. An inactive or absent username is an error. |

Response `data`:
`{"id": string, "file": string, "round": int, "player": string, "last_frame": int, "entries": timelineEntry[]}`,
with `id`/`round`/`player`/`last_frame` as in `inspect` (without a
requested frame range); `file` is the loaded path (`""` for a composed
buffer), matching `inspect`/`stream`. `entries` is always an array (never
`null`) in ascending frame order. Frame 0 is diffed against zero-valued
stats, so engine-initialized fields such as `level` and
`level_lines_needed` normally appear on frame 0 even with no input. Each
entry is:

| Field | Meaning |
| --- | --- |
| `frame` | Replay frame number. |
| `stats` | Omitted when no stat field changed on this frame. Otherwise an object containing **only** the stat fields that changed, each with its new absolute cumulative value. Top-level field names match `view.stats` (`combo`, `b2b`, `pieces`, `lines`, `garbage_sent`, `garbage_attack`, `garbage_receive`, `garbage_cleared`, `inputs`, `holds`, `score`, `level`, `level_lines`, `level_lines_needed`, `top_combo`, `combo_power`, `top_btb`, `btb_power`, `tspins`, `kills`, `clears`, `finesse`). When any nested field of `clears` or `finesse` changes, the whole nested object is included with its new cumulative values. Initialize the baseline with zero-valued scalar fields and zero-valued full `clears`/`finesse` objects, then apply entries in frame order: omitted fields stay at their previous value, and the result reconstructs `view.stats` at any frame. |
| `attacks` | Omitted when the frame generated no attacks. Otherwise the same `attackEvent[]` shape as a `frameData` entry, including attack events whose packets were entirely canceled or unsent; filter on packet `sent` for delivered garbage. |

Attack events and stat changes from the same frame share one entry.
Collecting entries requires simulating every frame of the round, but the
response carries no per-frame board state.

Example against the worked-example replay (`/replays/test.ttr`, where
frame 0 presses `moveLeft` and no attacks occur):

```json
{"command":"timeline","data":{"id":"r1","round":0,"player":"alice"}}
{"command":"timeline","data":{"id":"r1","file":"/replays/test.ttr","round":0,"player":"alice","last_frame":5,"entries":[{"frame":0,"stats":{"inputs":1,"level":1,"level_lines_needed":1}}]}}
```

## Frame views

`inspect` frames and `stream` `frame` responses share the `frameData`
shape: `{"frame": int, "view": {...}, "attacks": [...]}`.

**`frame`** is the replay frame number requested. **`view.frame`** is the
engine's internal frame counter, which is one ahead of it (the view is
captured after that replay frame has been ticked). Use the outer `frame`
for positioning; treat `view.frame` as engine-internal.

`view` fields:

| Field | Meaning |
| --- | --- |
| `board` | Cell values by row; row `0` is the bottom row. There are at least `height + buffer` rows (40 initially for a default 10×20 field with 20 buffer; the board can grow taller during play) of `width` cells each. Empty cells are `""`. |
| `falling` | The falling piece, or omitted when there is none. |
| `queue` | Upcoming piece types. `null` when the queue is empty. |
| `hold` | Held piece type, or `""` when nothing is held. |
| `has_hold` | Whether a piece is held. |
| `hold_locked` | Whether hold is currently locked out (usable again after the next lock). |
| `incoming` | Pending incoming garbage entries — see below. `null` when none. |
| `stats` | Cumulative simulated stats for this player — see below. |
| `dead` | Whether the simulated player has died. |
| `death_reason` | Death reason, or `""` while alive. |

Piece types (`mino`) are strings: `"i"`, `"j"`, `"l"`, `"o"`, `"s"`, `"t"`,
`"z"`, extended types such as `"i1"`, `"i2"`, `"i3"`, `"i5"`, `"l3"`,
`"oo"`, plus `"garbage"` and `"bomb"`, and `""` for an empty board cell.

`falling` (`PieceView`): `mino` (piece type), `x` (int origin column),
`y` (float origin row — fractional while gravity is mid-step), `rotation`
(0–3), `locking` (float lock progress), `safe_lock` (int), and `cells` —
the piece's absolute board coordinates as `{"x": int, "y": int}` objects,
row `0` at the bottom, matching `board`. Prefer `cells` for rendering;
`x`/`y` are the engine's piece origin, not a corner cell.

`incoming` entries: `{"amount": int, "size": int, "game_id": int, "at": int}`
— amount and size of the garbage line(s), the sending player's game ID,
and the engine frame at which the entry is scheduled to arrive.

`stats` fields: `combo`, `b2b`, `pieces`, `lines`, `garbage_sent`,
`garbage_attack`, `garbage_receive`, `garbage_cleared`, `inputs`, `holds`,
`score`, `level`, `level_lines`, `level_lines_needed`, `top_combo`,
`combo_power`, `top_btb`, `btb_power`, `tspins`, `kills`, a `clears`
object (`singles`, `doubles`, `triples`, `quads`, `pentas`, `real_tspins`,
`minitspins`, `minitspin_singles`, `tspin_singles`, `minitspin_doubles`,
`tspin_doubles`, `minitspin_triples`, `tspin_triples`, `minitspin_quads`,
`tspin_quads`, `tspin_pentas`, `all_clear`), and a `finesse` object
(`combo`, `faults`, `perfect_pieces`).

`attacks` entries describe garbage generated by that frame:
`{"frame": int, "piece": mino, "lines": int, "spin": string,
"b2b_before": int, "b2b_after": int, "combo": int, "multiplier": float,
"normal_raw": float, "special": int, "surge_raw": int, "allclear_raw": int,
"packets": [{"kind": string, "amount": int, "canceled": int, "sent": int}]}`.
`spin` is `"none"`, `"mini"`, or `"normal"`. Packet `kind` is `"normal"`,
`"surge"`, or `"allclear"`; packet amounts are post-multiplier, while the
`*_raw` fields are the pre-multiplier amounts.

Example `inspect` response, schematic — board rows beyond the first, the
tail of `queue`, and most `clears` fields are elided; the field names and
types shown are as on the wire:

```json
{"command":"inspect","data":{"id":"r1","round":0,"player":"alice","frame":0,"to":0}}
{"command":"inspect","data":{"file":"/replays/test.ttr","round":0,"player":"alice","last_frame":5,"frames":[{"frame":0,"view":{"frame":1,"board":[["","","","","","","","","",""], "… 39 more rows …"],"falling":{"mino":"o","x":0,"y":22.02,"rotation":0,"locking":0,"safe_lock":0,"cells":[{"x":0,"y":22},{"x":1,"y":22},{"x":0,"y":21},{"x":1,"y":21}]},"queue":["j","i","l","s","t","z","t"],"hold":"","has_hold":false,"hold_locked":false,"incoming":null,"stats":{"combo":0,"b2b":0,"pieces":0,"lines":0,"garbage_sent":0,"garbage_attack":0,"garbage_receive":0,"garbage_cleared":0,"inputs":1,"holds":0,"score":0,"level":1,"level_lines":0,"level_lines_needed":1,"top_combo":0,"combo_power":0,"top_btb":0,"btb_power":0,"tspins":0,"kills":0,"clears":{"singles":0},"finesse":{"combo":0,"faults":0,"perfect_pieces":0}},"dead":false,"death_reason":""},"attacks":[]}]}}
```

## Worked example

A complete session against a small replay with one player, `alice`
(requests are the lines a client writes; responses follow each request,
except that all of them may also be piped up front; `frame` views are
elided as `{ "...": "..." }`):

```json
{"command":"hello","data":{"version":1}}
{"command":"hello","data":{"version":1,"commands":["hello","ping","load","list","describe","unload","inspect","stream","timeline","simulate","summary","create_replay","merge_round","remove_round","replace_round","move_round","swap_players","show_leaderboard","edit_leaderboard","dump_replay"],"build":"<rev>"}}
{"command":"ping","data":{}}
{"command":"pong","data":{}}
{"command":"load","data":{"path":"/replays/test.ttr"}}
{"command":"load","data":{"id":"r1","path":"/replays/test.ttr","file":"test.ttr","version":1,"gamemode":"versus","ts":"2025-01-01T00:00:00Z","rounds":1,"players":1,"events":3,"final_time_ms":0,"round_info":[{"index":0,"players":[{"id":"u1","username":"alice","active":true,"game_id":0,"frames":5,"winner":false}]}]}}
{"command":"summary","data":{"id":"r1","player":"alice"}}
{"command":"summary","data":{"file":"/replays/test.ttr","players":[{"id":"u1","username":"alice","rounds":[{"round":0,"frames":5,"pieces":0,"attack":0,"cleared":0,"seconds":0.08333333333333333,"apm":0,"pps":0,"vs":0}],"total":{"frames":5,"pieces":0,"attack":0,"cleared":0,"seconds":0.08333333333333333,"apm":0,"pps":0,"vs":0}}]}}
{"command":"stream","data":{"id":"r1","round":0,"player":"alice","frame":3}}
{"command":"frame","data":{"frame":3,"view":{ "...": "..." },"attacks":[]}}
{"command":"frame","data":{"frame":4,"view":{ "...": "..." },"attacks":[]}}
{"command":"frame","data":{"frame":5,"view":{ "...": "..." },"attacks":[]}}
{"command":"stream","data":{"file":"/replays/test.ttr","round":0,"player":"alice","from":3,"to":5,"last_frame":5,"done":true}}
{"command":"bogus","data":{}}
{"command":"error","data":{"request":"bogus","message":"unknown command \"bogus\""}}
{"command":"unload","data":{"id":"r1"}}
{"command":"unload","data":{"id":"r1","unloaded":true}}
```

The session opens with the `hello` handshake negotiating protocol version
`1`; any command sent before it would have returned an `error` instead.
Note the `stream` request has no `to`, so it runs through the last frame
(5), and the unknown `bogus` command yields an `error` response while the
session continues.
