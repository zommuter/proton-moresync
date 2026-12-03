# proton-moresync

Standalone Go CLI that backs up Proton contacts and calendar to a local, git-versioned tree.
Plays the "mbsync role" — fetch + decrypt + emit standard files; ingestion into a downstream corpus tool is out of scope here.

See `ARCHITECTURE.md` for design decisions (with rationale + rejected alternatives) and
`ROADMAP.md` for the executor task queue. `TODO.md` carries only a summary line.

## Commands

```sh
go build -o backup ./cmd/backup   # build the CLI
go test ./...                      # run the test suite (pure-logic helpers; no network)
go vet ./...                       # static checks
make test                          # CI-grade entry point = go vet ./... && go test ./...
make build                         # = go build -o backup ./cmd/backup
make install                       # install systemd user units + env file
make enable                        # start the daily backup timer
make disable / make uninstall      # stop the timer / remove the units
```

`make test` is the definition-of-done check; `tests/`-style harnesses do not exist
here, the Go test files in `cmd/backup/` are the whole suite.

The only built binary is `./backup` (from `cmd/backup`). `cmd/spike` is the original
decrypt proof-of-concept, kept for reference; it is not part of the shipped product.

### CLI surface

```sh
./backup --output-dir ~/proton-backup [--max-skip-rate 0.05]
./backup gen-radicale-collections <args>   # Phase 2: emit a Radicale collection root
```

`gen-radicale-collections` is dispatched by a bare `os.Args[1]` comparison in
`cmd/backup/main.go` BEFORE `flag.Parse()`, so it takes its own argument list and the
top-level flags do not apply to it. Add any further sub-command the same way, or the
flag package will reject the sub-command name as an unknown argument.

## Testing

Tests are plain Go (`go test ./...`), stdlib + testify-free. They cover the pure-logic
helpers that need no Proton account, keyring, or network:

- `sanitize` (filename safety — path traversal, reserved chars, empty UID) —
  `sanitize_test.go`
- `vcardUID` / `icsUID` (UID extraction with fallback) — `uid_test.go`
- `wrapVCalendar` (VCALENDAR envelope idempotence + VEVENT wrapping) — `wrap_test.go`
- the skip log / `--max-skip-rate` gate (`skiplog.go`) — `skiplog_test.go`
- the Radicale collection generator (`radicale.go`) — `radicale_test.go`, including the
  invariant that the canonical backup tree stays byte-unchanged and the collection root
  is a separate directory
- `make test` existence itself — `makefile_test.go` asserts the Makefile keeps a `test`
  target, so removing it fails the suite rather than silently removing CI
- the Phase 3 write gate — `writegate_test.go` fails the suite if any non-test `.go` file
  under `cmd/backup` calls a Proton contact/calendar mutation method (verb × Proton noun:
  `Create|Update|Delete|Put|Patch|Post|Import|Upload` × `Contact|Calendar|Event|Label`).
  It is a GREEN guard, not a red spec, and it mechanizes the prose gate below. Do NOT
  delete it or widen its allow-list to make a write compile: the exit protocol is to delete
  the file in the SAME commit that lands the rehearsal harness, so opening the gate is a
  visible reviewed act. Its `scanned < 3` floor is fixture sanity — a scan that finds
  almost no files is a broken scan, not a clean repo

Network/crypto/keyring paths (`connect`, `unlockKeys`, `backupContacts`,
`backupCalendars`, `secrets.go`) are NOT unit-tested — they require a live Proton
account and OS keyring. Verify those manually per `docs/proton-backup-runbook.md`
and the `@manual` scenarios in BDD (see `features/`).

## Gotchas (hard-won; do not rediscover)

- **`appVersion` must be `Other_<SemVer>`** (`cmd/backup/auth.go`). The go-proton-api
  default `"go"` is rejected by Proton's API; `Other` renders as "unknown" in Proton
  security notifications — a Proton-side limitation, not a client bug.
- **`CalendarEventPart.Decode` is broken upstream** (value receiver discards the
  decrypted data). Always use the local `decryptPart` in `cmd/backup/calendar.go`.
- **Contact decryption needs ALL address keyrings**, not just the primary — a contact
  may be encrypted to any address key. `contactKR` combines the user key (decrypt) +
  every address key (verify); see `main.go`.
- **`gopenpgp/v2`, not v3** — the Proton fork pins v2 APIs; do not bump to v3.
- **resty replace directive** in `go.mod` points at `github.com/ProtonMail/resty/v2`;
  removing it breaks the build.
- **Session 9101 (locked scope)** after refresh is handled by purge + fresh-login retry
  in `main.go`; do not treat it as fatal.
- **Radicale `.Radicale.props` markers never go in the backup tree** (`radicale.go`).
  The generator writes a SEPARATE collection root that references the backup tree; the
  git-versioned canonical tree must stay byte-identical, and `radicale_test.go` pins
  both halves. A generator that writes into the backup tree would commit server state
  into the user's backup history.
- **The backup timer must not serve anything.** `proton-backup.service` opens no port and
  starts no daemon; Radicale runs as its own service if the user wants it. Do not chain
  one off the other.
- **OS / tooling**: Manjaro — `pamac`, never `pacman -S`. Go toolchain is system-wide
  (no `uv`; `uv` is for Python repos only). ISO-8601 dates, 24h, SI, de_CH context.

## Architecture

- **Language:** Go, using `github.com/ProtonMail/go-proton-api` (official Bridge library) + hydroxide's `protonmail` package for contact decryption
- **Auth:** SRP + 2FA via go-proton-api
- **Calendar decryption:** TURNKEY via `GetCalendarPassphrase+Decrypt` → passphrase; `GetCalendarKeys+Unlock` → keyring; per-part inline decrypt (see `decryptPart` in `cmd/backup/calendar.go`)

## Output contract

```
contacts/<uid>.vcf                    # vanilla RFC 6350 — no Proton-specific extensions
calendar/<cal-id>/<uid>.ics           # vanilla RFC 5545
.meta/contacts/<uid>.json             # Proton contact sidecar
.meta/calendar/<cal-id>/<uid>.json    # Proton calendar event sidecar
.meta/skipped.json                    # partial-backup manifest (present only when a run skipped objects)
```

- Canonical tree: `~/proton-backup` (its own git repo, pushed to `<backup-host>:src/proton-backup.git` daily)
- Runner script: `proton-backup-sync.sh` (repo root) fired by `systemd/proton-backup.timer`
- `.vcf` and `.ics` files must be parseable by any standard-compliant client (no Proton fields inline)
- `.meta/` sidecars are the only place Proton-specific data lives
  - contacts: `proton_id`, `cards` (raw encrypted/signed card data — `[]{Type,Data,Signature}`), `version`
  - events: `proton_id`, `calendar_id`, `shared_key_packet`, `calendar_key_packet`, `shared_events`, `calendar_events`, `version`
- UIDs are the standard vCard/iCal UID fields, used as filenames
- Skips (decrypt/verify failures) are non-fatal and recorded in `.meta/skipped.json`
  (`{total, entries:[{kind,id,reason}]}`), cleared on a clean run. `--max-skip-rate F`
  (default 1.0 = advisory) makes a run exit non-zero when the skip fraction exceeds F
  (see `skiplog.go`, id:0dfb)

## Phases

Phase status is NOT restated here — it is mutable and drifted once already (this file
said Phase 2 "deferred" while the Radicale adapter had shipped). The single source is
the `## Phasing` table in `ARCHITECTURE.md`, with its gate rationale; open work lives in
`ROADMAP.md` / `TODO.md`. What is durable, and what you must not undo:

- Phase 3 (two-way sync) is **build-gated**, not merely unscheduled. No write path is
  implemented until the rehearsal harness of
  `docs/meeting-notes/2026-06-15-1707-phase3-rehearsal-harness.md` is green against a
  throwaway account. Do not add a write/PUT/PATCH call to Proton in any item that is not
  explicitly that harness. `cmd/backup/writegate_test.go` enforces this mechanically for
  `cmd/backup`; `cmd/spike` is currently OUT of its scan.
- Phase 2 serves the backup tree read-only; the serving step is a manual runbook action,
  never started by `proton-backup.service`.

## Key dependencies

- `github.com/ProtonMail/go-proton-api` — official Proton API client (auth, contacts, calendar endpoints)
- `github.com/emersion/hydroxide/protonmail` — reference for contact E2E decryption
- `github.com/ProtonMail/gopenpgp/v2` — E2E crypto primitives (v2, not v3)

## Scope

**In scope:** contacts + calendar only.
**Out of scope:** mail (covered by protonmail-bridge + mbsync), Drive (rclone), Pass (manual export), downstream corpus ingestion plugins.

## Spike findings (2026-06-04)

- **Contact decrypt:** `contact.Cards.Merge(kr)` is TURNKEY. Must iterate ALL `addrKRs` — contacts may be encrypted to any address key.
- **Calendar decrypt:** FULLY TURNKEY: `GetCalendarPassphrase+Decrypt` → passphrase; `GetCalendarKeys+Unlock` → keyring; per-part `Decrypt` → VEVENT. No hand-assembly needed.
- **`CalendarEventPart.Decode` bug:** value receiver discards decrypted data — must inline decrypt logic (see `decryptPart` in `cmd/spike/main.go`).
- **CAPTCHA:** composite token `hvToken:prefix+hcaptchaResponse` required. Bare hvToken rejected. Session persistence (`NewClientWithRefresh`) makes CAPTCHA one-time-only. Phase 1 automation: chromedp.
- **Session:** persisted at `~/.local/state/proton-moresync/session.json` (0600). Subsequent runs skip auth entirely.

## Related projects

- Downstream corpus search tool — future `vcard` / `calendar` ingestion plugins will ingest this tree
- Backup runbook: `docs/proton-backup-runbook.md` — references this project + mbsync + rclone for full Proton coverage

## Prior art (read before reverse-engineering a Proton endpoint)

`docs/research/2026-11-23-proton-cli-prior-art.md` surveys the third-party Proton clients
that overlap this repo, with what each one does and does not give us. The durable facts:

- `roman-16/proton-cli` (MIT, Go) has its own API client on `go-srp` + `gopenpgp/v3` and
  drives calendar/contact create-update-delete through raw API calls — which
  go-proton-api does NOT offer for calendar writes. All its code is under `internal/`, so
  Go forbids importing it; reuse means copying code (MIT permits) or shelling out, and its
  v3 crypto conflicts with this repo's v2 pin. It is the reference to read FIRST when the
  Phase 3 write path opens.
- CalDAV/CardDAV-serving prior art exists and is closer to Phase 2/3 than proton-cli is:
  `develonrails/carbonate` (MIT, Go, on go-proton-api, writes), `Barben360/proton-calendar-bridge`
  (MIT, Go), `WentTheFox/caloxide` (MIT).
- The survey's recommendations are recommendations, not decisions; the open questions they
  raise are tracked as ledger items, not here.

## Founding meeting

`docs/meeting-notes/2026-05-29-1313-proton-moresync-scope-codereuse.md`

## Relay contract <!-- relay-executor contract v29 -->

This repo is managed by a reviewer/executor relay. Read
`~/.claude/skills/relay/references/executor-contract.md` (in the dotclaude-skills
checkout: `relay/references/executor-contract.md`) before working on any item, then follow
its rules exactly. Do not invoke the relay skill: it injects the orchestrator, not the contract.
