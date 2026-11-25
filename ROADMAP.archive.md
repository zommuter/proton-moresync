# ROADMAP archive
- [x] Harden `sanitize` against path traversal and reserved names [ROUTINE] <!-- id:0ad0 --> — done 2026-06-13 (C5; green)
  - **Acceptance**: `sanitize` never returns a value that can escape the output
    tree or collide with a filesystem-special name. Specifically: a UID of `..`,
    `.`, or any value containing a path separator must not yield a usable parent-
    directory reference; leading/trailing dots and whitespace are stripped or
    replaced; the empty result still falls back to `"unknown"`. Existing safe UIDs
    (normal vCard/iCal UIDs) are returned essentially unchanged.
  - **Tests**: `cmd/backup/sanitize_test.go::TestSanitizeRejectsPathTraversal`,
    `::TestSanitizeStripsLeadingDots`, `::TestSanitizePreservesNormalUID`,
    `::TestSanitizeEmptyFallsBackToUnknown` (all marked `# roadmap:0ad0`) (currently RED)
  - **Done-check**: `go test ./cmd/backup/ -run TestSanitize -v`
  - **Context**: `cmd/backup/write.go` (`sanitize`). The current implementation only
    replaces a fixed set of reserved chars; `..` and leading-dot UIDs pass through.
    `sanitize` output is used as a filename component in `writeContact`/`writeEvent`.
    Keep the public behaviour (returns a string; `""` → `"unknown"`).
- [x] Add a CI-grade `make test` target and document it [ROUTINE] <!-- id:3c7c --> — done 2026-06-13 (C5; green)
  - **Acceptance**: `make test` runs `go vet ./...` then `go test ./...` and exits
    non-zero if either fails. `make build` still works. The target is listed in
    `make help` if a help target exists, otherwise in the Makefile's `.PHONY` line
    and a one-line comment. README/CLAUDE.md already reference `go test ./...`; the
    Makefile target must match that command.
  - **Tests**: `cmd/backup/makefile_test.go::TestMakefileHasTestTarget` — a Go test
    that shells out to `grep` the repo `Makefile` for a `test:` target running
    `go test` (marked `# roadmap:3c7c`) (currently RED)
  - **Done-check**: `go test ./cmd/backup/ -run TestMakefileHasTestTarget -v && make test`
  - **Context**: `Makefile`. Add `test` to `.PHONY`. Keep it dependency-free
    (no golangci-lint install — vet only). The Go test locates the Makefile via
    `runtime.Caller` + walking up to the repo root, or via the `MORESYNC_ROOT`
    env var if set.
- [x] Phase 2 design: read-only live view (Radicale / vdirsyncer / DAVx5) [HARD — strong model] <!-- id:d407 --> — done 2026-06-15 (design; Radicale picked, vdirsyncer deferred to P3, DAVx5 = consumer client; spawned id:6aad)
  - **Why HARD**: open-ended architecture choice across three external tools with
    different trust/deployment models; needs a design meeting, not a code change.
  - **Acceptance**: a meeting note under `docs/meeting-notes/` that picks ONE
    serving path (or explicitly defers with a trigger), records rationale + rejected
    alternatives, and either spawns sized `[ROUTINE]` follow-ups or sets a reopen
    trigger. No production code before the decision.
  - **Decision**: `docs/meeting-notes/2026-06-15-1623-phase2-readonly-live-view.md` —
    serving path = **Radicale** (CalDAV+CardDAV, read-from-disk); vdirsyncer is a
    sync *client*, reclassified to Phase 3; DAVx5/Thunderbird/Apple are consumer
    clients (no decision). Canonical `.vcf`/`.ics` tree stays untouched. Spawned the
    sized ROUTINE id:6aad below.
- [x] Phase 2 Radicale collection adapter + config + runbook [ROUTINE] <!-- id:6aad --> — done 2026-06-15 (C5; green)
  - **Acceptance**: a generator (Go in `cmd/backup` or a sibling, taking the backup
    root + a Radicale collection root) materialises a **separate** Radicale collection
    root that *references* the backup tree — a single address-book collection wrapping
    `contacts/*.vcf`, and one calendar collection per `calendar/<cal-id>/` — emitting
    the per-collection `.Radicale.props` markers (UUID + component-type: VADDRESSBOOK
    vs VCALENDAR) **into the collection root only, NEVER into the git-versioned backup
    tree**. Ship a documented read-only-localhost `radicale.conf` snippet and a runbook
    section. Hard gates: (a) the canonical backup tree is byte-unchanged after running
    the generator; (b) no network port is opened and no daemon is auto-started by the
    backup timer / `proton-backup.service`; (c) the DAV server, if run, lives in its
    own service (e.g. `proton-moresync-dav.service`) or a manual invocation, never
    chained off the backup unit.
  - **Tests**: a Go test (`# roadmap:6aad`) over a temp backup tree asserting: the
    generated collection root contains one address-book collection + one calendar
    collection per calendar dir; each carries a `.Radicale.props` with the correct
    component type; the original `contacts/` and `calendar/` files are unmodified
    (mtime/content) by the generator. Pure offline — no live account, no network, no
    crypto. (currently RED — no generator exists yet)
  - **Done-check**: `go test ./cmd/backup/ -run TestRadicale -v`
  - **Context**: `docs/meeting-notes/2026-06-15-1623-phase2-readonly-live-view.md`
    carries the full rationale and the rejected alternatives (vdirsyncer-as-server,
    bare static HTTP, embedding a DAV server in the binary, re-laying-out the canonical
    tree). Reference (symlink or copy-on-change) the backup files from the collection
    root; do not duplicate or rewrite them. Read-only only — no write-back (that is
    Phase 3, gated on the rehearsal harness, id:56c9).
- [x] Phase 3 design: two-way sync rehearsal harness [HARD — strong model] <!-- id:56c9 --> — done 2026-06-15 (design; 5-step round-trip protocol, semantic baseline-(b) gate + allow-changed list + decrypt/verify clause, re-encrypt-not-replay, throwaway account under distinct keyring service, contacts-before-calendar ordering justified by key-model complexity, modify-only scope fence; write path build-gated on a throwaway-account reopen trigger)
  - **Why HARD**: write-back can corrupt a live Proton account; the rehearsal
    round-trip protocol and the contacts-before-calendar ordering are safety-critical
    judgment calls.
  - **Acceptance**: a design note defining the test-account round-trip protocol
    (read → modify → write → read-back-identical) and its pass/fail gate, with the
    contacts-write-first ordering justified. No write path is implemented until the
    rehearsal harness exists and is gated green.
  - **Decision**: `docs/meeting-notes/2026-06-15-1707-phase3-rehearsal-harness.md` —
    5-step per-object round-trip (backup→modify-one-field→write-back-via-re-encryption→
    re-backup→assert); pass/fail = semantic field-set equality on the object under test
    (modulo a reviewed allow-changed list for server bookkeeping) + byte-identical
    bystander sidecars + re-fetched object still decrypts & verifies; write step must
    exercise the encrypt/sign path, never replay stored ciphertext; throwaway account
    under a distinct `proton-moresync-rehearsal` keyring service, live round-trip
    `@manual`, gate logic offline-testable; contacts-write-first justified by key-model
    complexity; modify-only scope (create/delete fenced out). Write path build-gated —
    reopen when a disposable test account exists and Phase 3 is wanted; no ids minted yet.
- [x] Decryption-failure observability pass [HARD — strong model] <!-- id:0dfb --> — done 2026-06-15 (manifest + opt-in threshold; advisory default per observe-before-preventing)
  - **Why HARD**: deciding what "acceptable skip rate" means and whether a partial
    backup should fail loudly is a policy judgment, not a mechanical change.
  - **Acceptance**: a design note + minimal implementation deciding how
    `backupContacts`/`backupCalendars` should surface skipped objects (currently
    just a count printed to stdout). Options to weigh: exit non-zero above a
    threshold, write a `.meta/skipped.json` manifest, or stay advisory. Decision
    recorded with rationale before any behaviour change.
  - **Done**: chose manifest (`.meta/skipped.json`, always written/cleared) +
    opt-in `--max-skip-rate` (default 1.0 advisory). See
    `docs/meeting-notes/2026-06-15-1613-decryption-failure-observability.md`,
    `cmd/backup/skiplog.go`, tests `cmd/backup/skiplog_test.go` (`# roadmap:0dfb`).

- [x] [HARD] Deep dive: fork Proton Mail Bridge for a local CalDAV/CardDAV passthrough? (inbound routed:adb5 side finding, item 5 of the proton-cli survey) -- delivered 2026-11-25 by handoff C5: `docs/research/2026-11-25-bridge-fork-caldav-passthrough.md`, all four done-check clauses run and green. The RECOMMENDATION in it is a recommendation; the adoption call is the owner's and is not recorded as made. <!-- id:cbfe36 -->
  - **Why HARD**: the output is a judgment under a licence constraint (GPL-3.0 vs this
    repo's MIT), weighed against three existing MIT Go projects that may already do the
    job. No test can decide it, and getting it wrong means either a licence breach or
    rebuilding something that already exists.
  - **Deliverable**: ONE document,
    `docs/research/<YYYY-MM-DD>-bridge-fork-caldav-passthrough.md`, with these six
    `##` headings, each answering its question from cited evidence (a URL, a file path in
    a named repo, or a `go.mod` line) -- not from recollection:
    1. `## Licensing` -- GPL-3.0 (Proton Mail Bridge) vs MIT here. Does serving CalDAV
       from forked Bridge code force GPL on the derivative, does it have to live in a
       separate repo, and what happens to this repo's MIT licence either way.
    2. `## Upstream rebase cost` -- Bridge's release cadence and how large the touch
       surface of a CalDAV/CardDAV passthrough actually is, with the files named.
    3. `## Session sharing with mail` -- whether one Proton login/session can serve mail
       and DAV at once, and what that does to this repo's keyring story
       (`cmd/backup/secrets.go`, service `proton-moresync`).
    4. `## Relation to Phase 2 and the Phase 3 gate` -- a passthrough that serves writes
       IS a write path, so state explicitly whether the option is reachable before the
       rehearsal harness (ARCHITECTURE.md "Gate spec", TODO id:e436) and whether it would
       bypass `cmd/backup/writegate_test.go`.
    5. `## Existing MIT Go prior art` -- `develonrails/carbonate`,
       `Barben360/proton-calendar-bridge`, `WentTheFox/caloxide`: for each, what it
       serves, whether it writes, which Proton client library it uses, and whether it
       already covers the use case. Evidence from each repo, not from the summary in
       `docs/research/2026-11-23-proton-cli-prior-art.md`.
    6. `## Recommendation (not a decision)` -- ranked options, each with its weaknesses
       stated. Adoption is the owner's call; this item neither adopts nor forks.
  - **Acceptance**: that document exists with all six sections, each carrying substantive
    body text and at least one citation; and the repo's code and dependencies are
    UNCHANGED by this item (no fork, no vendoring, no `go.mod` edit, no new sub-command).
    `make test` still green.
  - **Done-check** (run from the repo root; each clause can go red on its own):
    1. `f=$(ls docs/research/*-bridge-fork-caldav-passthrough.md)` names exactly one file.
    2. All six sections present and substantive:
       `awk '/^## /{if(h!="")printf "%s\t%d\t%d\n",h,n,c; h=$0; n=0; c=0; next} h!=""{if(NF)n++; if($0 ~ /https?:\/\/|\.go|\.md|go\.mod/)c++} END{if(h!="")printf "%s\t%d\t%d\n",h,n,c}' "$f"`
       prints 6 rows whose headings match Licensing / Upstream rebase cost / Session
       sharing / Relation to Phase 2 / Existing MIT Go prior art / Recommendation, and
       every row has body-lines >= 3 and citations >= 1. A missing, stub, or
       citation-free section fails here by name.
    3. `git diff --stat "$(git merge-base HEAD main)"..HEAD -- '*.go' go.mod go.sum` prints
       nothing (the no-code-change fence).
    4. `make test` exits 0.
  - **Residual NOT covered by the done-check, deliberately**: whether each answer is
    CORRECT. A heading-and-citation check proves the questions were addressed with
    sources, never that the licence reasoning is sound. That judgment is the reviewer's at
    audit and the owner's at adoption; the item is closed on the document existing and
    holding up to review, and the recommendation stays a recommendation until the owner
    rules on it.
  - **Context**: `docs/research/2026-11-23-proton-cli-prior-art.md` item 5 is the lead,
    and CLAUDE.md's "Prior art" section the durable summary. The Phase 2 decision it must
    be weighed against is ARCHITECTURE.md "Phase 2 serving: a SEPARATE Radicale collection
    root (id:6aad)". Do not open a Proton write call anywhere in `cmd/` while answering
    this: the gate above and `writegate_test.go` both still bind.
