# Roadmap <!-- fables-turn roadmap v1 -->

Executor-facing task spec. Each item is sized for ONE Sonnet session. Items are
the single source of truth — TODO.md carries only a summary line. Executors tick
checkboxes; only the reviewer adds, removes, or re-scopes items.

Tests live in `cmd/backup/*_test.go` (package `main`). Run with `make test`
(= `go vet ./...` + `go test ./...`). A `[ROUTINE]` item here has FAILING tests
committed (C3) — an executor is done when its item's tests go green plus a refactor
pass, nothing else.

There are currently NO `[ROUTINE]` items, so there is no C3 Go red spec to write: the
code-shaped work the repo has left -- the Phase 3 write path -- is build-gated behind a
throwaway test account (ARCHITECTURE.md "Gate spec"; TODO id:e436, parked
`@owner-gated`), and writing a red Go test for it now would pin an interface nobody may
implement until the gate opens. The one non-owner item below (id:cbfe36) is a `[HARD]`
research spike whose deliverable is a document, so its done-check is a structural check
on that document rather than a Go test.

## Items

- [ ] [INPUT - decision] QR-login / session-fork probe (adoption-triggered) — 🚧 GATED (auto, id:3801; route:human): Adoption/human-gated: needs live Proton forks API probe (borrowed ChildClientID), gated on first external user (TODO id:96d7); not pool/executor-dispatchable (id:2d20). — needs /relay human <!-- id:5cc5 -->
  - **Why HARD**: requires probing Proton's `auth/v4/sessions/forks/{selector}`
    behaviour with a borrowed/generic `ChildClientID` — undocumented API behaviour,
    must yield a documented yes/no before any code.
  - **Acceptance**: a documented yes/no on `ChildClientID` acceptance for an
    `Independent` fork, plus AES-GCM payload decrypt under `sk` → `keyPassword`
    verified or refuted. No production code before the probe result. Gated on a
    first external user (TODO id:96d7).

- [ ] [INPUT - access] @manual Migrate the 14 legacy checkpoint tags into `refs/relay/ckpt` (inbound routed:b32c from dotclaude-skills id:8206) <!-- id:451b -->
  - **Why human-run**: every step is a ref write or a remote push, and relay children
    never push. The `github` remote is PUBLIC, so `ckpt-migrate.sh` REFUSES it by design
    (`lib-private-remote.sh`: a remote that cannot be proven private is treated as
    public, and a public remote's clones are not ours to rewrite). Deleting its
    checkpoint tags is an owner action, fleet-approved 2026-10-01.
  - **Measured state (re-measured by review 2026-10-24)**: 14 tags under
    `refs/tags/relay-ckpt-*` locally; `refs/relay/ckpt/` holds 1 (the
    `20261024-1816` handoff checkpoint) and GROWS by one per relay turn, so it is
    not a fixed baseline; both remotes carry the same 14
    (`git ls-remote --tags <remote>` lists 28 lines each, annotated tags emitting a
    `^{}` line apiece). `origin` is `fievel:src/proton-moresync.git` (private);
    `github` is `git@github.com:Zommuter/proton-moresync.git` (public).
  - **Steps**:
    1. `~/.claude/skills/relay/scripts/ckpt-migrate.sh <repo> ` — dry run, writes
       nothing. Exit 3 means a name exists in both namespaces with different objects:
       stop, nothing is guessed.
    2. `~/.claude/skills/relay/scripts/ckpt-migrate.sh <repo> --apply --remote origin`
       — moves the local refs and the private fievel remote.
    3. For `github`, check every name matches
       `^refs/tags/(relay|fable)-ckpt-[0-9]{8}-[0-9]{4}(-[0-9]+)?$` FIRST, then
       `git push github --delete <tags>`.
  - **Acceptance**: `git describe --tags` reports a release-shaped name (or nothing),
    never a checkpoint; the checkpoint history is still readable under
    `refs/relay/ckpt/` (relay readers handle both namespaces, so nothing breaks either
    way — this is describe/tag-listing hygiene, never a correctness fix).
  - **Done-check** (reviewer-corrected 2026-10-24: the previous form asserted
    `git for-each-ref 'refs/relay/ckpt/*' | wc -l` prints 14, a WHOLE-NAMESPACE
    counter that every new relay checkpoint moves -- it was already 1-not-0 before the
    migration ran, so it would have read red on a correct migration and green on a
    partial one. Assert per NAME instead, id:1c4d):
    1. BEFORE the apply, capture the name list:
       `git for-each-ref --format='%(refname:strip=2)' 'refs/tags/relay-ckpt-*' 'refs/tags/fable-ckpt-*' > ~/ckpt-legacy-names` (14 lines).
    2. After: `git for-each-ref 'refs/tags/relay-ckpt-*' 'refs/tags/fable-ckpt-*'`
       prints nothing, and
       `while read n; do git rev-parse --verify -q "refs/relay/ckpt/$n" >/dev/null || echo "MISSING $n"; done < ~/ckpt-legacy-names`
       prints nothing (every one of the 14 names survived the move).
    3. `git ls-remote --tags origin | grep -cE 'refs/tags/(relay|fable)-ckpt-'` and the
       same for `github` both print 0 (grep exits 1 on no match, which is the pass).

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

## Regression coverage (no open item)

`cmd/backup/uid_test.go` and `cmd/backup/wrap_test.go` cover `vcardUID`, `icsUID`,
and `wrapVCalendar`, which were already correct at handoff. They are committed as
green regression tests, not as item specs. Tokens `5334` and `a077` were originally
earmarked for these and are now unused/free.

## Notes for executors

- Tests are `package main` in `cmd/backup/` — they can call unexported helpers
  directly. No build tags needed.
- Do NOT attempt to test network/crypto/keyring paths in unit tests; those need a
  live account and are covered by the `@manual` BDD scenarios in `features/`.
- After turning an item green, do a refactor pass (naming, dead code) and tick the
  checkbox here AND decrement the TODO.md summary count.
