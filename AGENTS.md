# AGENTS.md

This repository is an offline **TETR.IO engine and replay conformance toolkit**. It
replays recorded `.ttrm`/`.ttr` games through a deterministic local engine and compares
the outcome with the recorded ledger.

The design direction is fixed: offline engine and replay system only.

## 1. Think first — long, and out loud

Do not rush to code. Before acting, write down:

- the exact behaviour being changed;
- the evidence for it (replay fixture, client identifier, recorded stats);
- the blast radius (local engine and test corpus only);
- the smallest safe test;
- how to roll back.

If any of those is missing, stop and gather evidence instead of trying something. A
plausible guess is not a basis for a commit here.

Rules of engagement:

- Prefer offline verification. Unit tests and `simulate` are always cheaper and safer
  than reasoning from intuition.
- Change one thing at a time. Never mix a refactor with a behaviour change.
- Do not add speculative fields, fallbacks, retries, or "just in case" code that could
  hide an engine or replay mismatch. Fail closed and log the real error.
- When unsure, ask the user.

## 2. Never assume — verify against the client and the replays

`tetrio.js` is the source of truth for engine semantics. It is not committed. A local
dump may exist at `./tetrio.js` (gitignored); otherwise fetch
<https://tetr.io/js/tetrio.js>. Re-fetch when the client updates: identifiers and line
numbers move, so always grep the bundle you are actually working against rather than
trusting an old citation.

Recorded replays are the proof for outcomes: piece count, lines, garbage sent, final
stats, and death reason. The recorded stats are the ledger; if the engine
disagrees, the replay wins and the engine is wrong until proven otherwise.

Evidence hierarchy:

1. **Recorded replays** (`.ttrm`/`.ttr`) for outcomes, timing, and sparse-option
   defaults.
2. **The real client** (`tetrio.js`) for engine semantics the replays do not exercise.
3. **Triangle** and local docs are hints, never proof. Triangle reportedly desyncs.

Practical checks:

```sh
# search the exact identifier, not a guessed line number
grep -n "<identifier>" tetrio.js

# identify the local dump
sha256sum tetrio.js
```

Every commit that encodes client behaviour must name its proof in the body: a replay
fixture and assertion, or a `tetrio.js:<line>` with the bundle version/hash. If you
cannot cite it, you have not verified it.

## 3. Offline-only boundary

These are hard constraints. Do not weaken them.

- **Recorded input only.** The engine consumes recorded `.ttrm`/`.ttr` replay files
  and the `tetrio.js` semantics described in section 2; it does not play games itself.
- **Replay input is JSON.** Do not implement alternate binary codecs, msgpack,
  theorypack, or Amber bytecode.
- **Replay corpus stays local.** Do not commit `.ttrm`/`.ttr` files, `tetrio.js`, or
  reference caches.

## 4. Build and test gates

Go 1.24+ (module `github.com/icly-dev/goteto`; developed on 1.26.x).

```sh
gofmt -w ./cmd ./internal
go build ./...
go vet ./...
go test ./...
go test -race ./internal/engine ./internal/replay ./internal/sim
```

`goteto` is a JSONL stdio server: one request object per stdin line, one response
object per stdout line. It keeps loaded replays in memory until `unload` or
stdin EOF.

```sh
go build -o /tmp/goteto ./cmd/goteto
REPLAY="$HOME/Downloads/Replays/replay4.ttrm"
printf '%s\n' \
  '{"command":"hello","data":{"version":1}}' \
  "{\"command\":\"load\",\"data\":{\"path\":\"$REPLAY\"}}" \
  '{"command":"simulate","data":{"id":"r1","round":12,"player":"icly"}}' \
  '{"command":"summary","data":{"id":"r1","player":"icly"}}' \
  '{"command":"inspect","data":{"id":"r1","round":12,"player":"icly","frame":926,"to":926}}' | /tmp/goteto
```

`stream` emits one `frame` response per frame and a final `stream` response. Run a
corpus by loading each file and calling `simulate` with the returned id. Expected for
the full corpus: `early=0`, pieces/lines/garbage-sent exact. Niche files are run
individually. Do not commit `.ttrm` files, `tetrio.js`, or reference caches.

## 5. Engine determinism rules

The engine is the long pole. Preserve these invariants:

- One goroutine owns the engine. `Engine.Tick(inputs)` is the only mutator.
- No `time.Now()`, timers, goroutines, or map-iteration order inside the engine. The
  engine has no wall clock; callers drive frames, and the frame counter is the only
  time.
- Fixed tick order: incoming IGEs stamped at the current frame, then keys scheduled for
  that frame, then gravity/lock, then increment the frame. Do not reorder.
- `Snapshot`/`Restore` must round-trip exactly. The engine never hands out a mutable
  pointer.
- No floating-point shortcuts in RNG, bag order, garbage timing, or damage.
- Any rule change needs a replay-based regression. A passing unit test alone is not
  proof of client parity.

## 6. Code and commit conventions

- Keep packages separated: `internal/engine` must not import replay or command-line
  code; `internal/replay` must not require the engine.
- Match the surrounding style.
- Comments are the exception, not the default: most declarations carry none, exported
  or not. No lint in this repo requires doc comments, so a missing comment is never a
  defect and a paraphrase of the signature is never a reason to add one.
- A surviving comment states one fact a reader cannot see at the declaration: an ordering
  constraint, an RNG draw, a table, a sentinel or fallback, a coordinate or frame origin,
  a client-to-local translation, or an API contract (units, inclusivity, the meaning of an
  unnamed bool or error, a synchronous callback). One short sentence, wrapped near 90
  columns. The declaration directly below is usually subject enough; restating its name
  or merely paraphrasing it earns nothing.
- Body summaries survive only as one-line navigational headers on unexported functions
  in large files, and only where the signature hides return meaning (tuple order, a
  sentinel, a fallback). If the body is short enough to read from the declaration, delete
  the summary. Package comments state only format or layout facts not visible in the
  package; one that paraphrases the package name is deleted.
- A comment never narrates the change that produced it ("this was wrong because…",
  "the fix is…"), documents an absent field or alternative, or carries the `tetrio.js`
  citation. The proof belongs in the commit body.
- No TODO/FIXME notes, commented-out code, banner comments, or hedge words ("intentionally",
  "simply", "just", "clearly"). Compiler directives (`//go:embed`) are code, not comments.
  If a line needs a paragraph, simplify the code or move the paragraph into a doc.
- Commits are small, single-purpose, and revertable. `main` stays green:
  `go build ./... && go test ./...`.
- Commit subject names the scope (`engine:`, `replay:`, `sim:`, `cmd:`). The body says
  **why** and names the exact test/command or client line that verifies it.
- Formatting/generated churn gets its own `chore:` commit.
- Commit automatically once a change is done and the §4 gates and §7 checklist pass; do
  not wait to be asked, and do not push or tag unless asked. One commit per
  single-purpose change. If the gates fail or the work is incomplete, do not commit —
  surface the failure instead.
- Tag milestone heads once the acceptance check passes. Uncertain work stays on a
  short branch; no fix-forward on `main`.

## 7. Before you call a change done

- [ ] I can name the replay fixture or client identifier that proves every behaviour I
      changed.
- [ ] Every comment added or kept states a fact invisible at its declaration (§6); the
      rest were deleted, not paraphrased.
- [ ] Offline build, vet, and tests pass; race tests pass for engine/replay/sim changes.
- [ ] A new or updated test pins the behaviour, and I saw it fail without the fix.
- [ ] No replay data, `tetrio.js`, or caches are staged.
- [ ] The offline-only boundary holds (section 3).
- [ ] A moderate-to-large protocol change (a command added, renamed, or removed; the
      envelope, a request field, or a response shape changed) was delegated to a UX
      subagent with fresh context, which drove the affected commands end-to-end from
      `docs/jsonl-communication.md` and reported every ambiguity, naming problem, and
      error message it hit.
- [ ] Docs and commit message state the evidence and the why.
- [ ] Committed automatically as one single-purpose commit (§6); pushed only if asked.
