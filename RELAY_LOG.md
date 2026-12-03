# Relay log <!-- merge=union; append-only — never edit or reorder past entries -->

## 2026-06-15 — executor (sonnet)

Worked id:6aad — Phase 2 Radicale collection adapter red→green→refactor.
Implemented generateRadicaleCollections(backupRoot, collRoot) in cmd/backup/radicale.go:
creates a separate Radicale collection root with one VADDRESSBOOK collection (contacts/)
and one VCALENDAR collection per Proton calendar directory, emitting .Radicale.props JSON
markers and symlinking canonical .vcf/.ics files. The backup tree is never modified.
Added CLI sub-command dispatch in main.go (gen-radicale-collections --backup-dir --collection-root).
Added Phase 2 runbook section + radicale.conf snippet to docs/proton-backup-runbook.md.
Updated README.md Phase 2 status and TODO.md ROADMAP count 4→3. All 4 TestRadicale*
tests green; full go test ./... + make test green.
Friction: none — well-scoped item, design note (id:d407) carried all needed context.

## 2026-06-13 13:45 — reviewer (claude-opus-4-8, handoff)

Handoff turn on a Go CLI (Proton contacts + calendar backup) that was code-complete
through Phase 1 but had ZERO tests. C1: refreshed CLAUDE.md (added Commands/Testing/
Gotchas + the fables-executor contract v2 pointer) and wrote ARCHITECTURE.md with the
seven major decisions and their rejected alternatives (scope, output contract, keyring
auth, manual CAPTCHA, inline decryptPart, deferred QR-fork, phasing). C2: ROADMAP with
6 open items. C3: discovered that `vcardUID`/`icsUID`/`wrapVCalendar` were already
correct — their tests went green pre-implementation, so they are committed as
regression coverage (no open item, tokens 5334/a077 freed) rather than as ROUTINE
specs. Genuinely-red ROUTINE items: `sanitize` path-traversal hardening (id:0ad0) and
a `make test` target (id:3c7c). C4: `@manual` Gherkin (live Proton account needed, not
automatable) + 2 REVIEW_ME entries on the sanitize-hardening interpretation. C5:
executed id:0ad0 (sanitize hardening) full red→green→refactor — see below.

## 2026-06-13 13:59 — reviewer (claude-opus-4-8, fable-down pilot)

Handoff C1–C5 (Opus pilot, Fable down): refreshed CLAUDE.md + new ARCHITECTURE.md (7 decisions), 6-item ROADMAP (2 ROUTINE/4 HARD), first test suite (red specs + regression coverage for already-correct UID/wrap helpers), @manual Gherkin (live-Proton CLI), 2 REVIEW_ME entries. C5 executed id:0ad0: sanitize path-traversal hardening red→green→refactor. go vet/build clean; only open item 3c7c (make test target) remains red.

## 2026-06-13 14:18 — reviewer (claude-opus-4-8, fable-standin, opus-pilot)

Re-review marker retrofit: the 2026-06-13-1359 handoff was Opus standing in for Fable (Fable outage). Prior tag label said 'fable-down pilot' which the id:9821 detection grep (fable-standin) misses. This checkpoint carries the literal marker so an independent Fable session re-reviews the full C1–C5 handoff. No code change. INDEPENDENT FABLE RE-REVIEW PENDING.

## 2026-06-13 15:12 — reviewer (claude-opus-4-8, fable-standin, relay-loop)

review 20260613-1450: 1 commit audited clean (id:0ad0 sanitize verified green, genuine impl), only red test is EXPECTED-RED 3c7c, contract pointer v2 in sync, REVIEW_ME pruned

## 2026-06-13 — executor (sonnet)

Worked id:3c7c — added `test:` target to Makefile running `go vet ./...` then `go test ./...`; declared `.PHONY`; `TestMakefileHasTestTarget` went red→green; full `go test ./...` stays green; ticked checkbox in ROADMAP.md and decremented TODO.md ROADMAP count 5→4.
Friction: none — well-scoped item, straightforward Makefile addition.

## 2026-06-13 15:29 — executor (sonnet, relay-loop)

executor: id:3c7c make test target — go vet + go test, all tests green

## 2026-06-14 09:42 — reviewer (claude-opus-4-8, relay-loop)

review 20260614-0942: 3 docs commits since fable-ckpt-1529 audited CLEAN — e67fde5 (WIP overstatement) → 1137ee5 (correct: Phase 1 done+verified, @verified annotation on unattended-re-run scenario in backup.feature) → 52b3c1a (drop CLAUDE.md Status block). Net diff = only features/backup.feature @manual→@manual @verified. User's 2026-06-14 memory feedback (feedback-relay-findings-flow-back) explicitly endorses BOTH 1137ee5 (@verified flow-back) and 52b3c1a (Status-block revert) by commit hash — this lands exactly where directed, not gaming. No test files touched/deleted; go test + make test green; contract pointer v2 in sync; README Phase-1-done consistent. ROADMAP unchanged: 2 ROUTINE closed, 4 HARD open (d407/56c9/5cc5/0dfb). routine_open=0.

## 2026-06-14 09:47 — reviewer (claude-opus-4-8, fable-standin, relay-loop)

review 20260614-0942: 3 docs commits since fable-ckpt-1529 audited clean (Status add+revert + @verified flow-back), user-endorsed by hash, no test changes, go test + make test green, contract v2 in sync, routine_open=0

## 2026-06-15 16:27 — strong-execute (claude-opus-4-8, fable-standin, relay-loop)

relay(hard): C5 d407 — Phase 2 read-only live-view design picks Radicale (vdirsyncer→P3, DAVx5=client); spawned ROUTINE id:6aad

## 2026-06-15 16:54 — executor (sonnet, relay-loop)

id:6aad Phase 2 Radicale collection adapter green: generateRadicaleCollections + CLI sub-command + runbook section; 4 TestRadicale* pass; make test clean; routine_open=0

## 2026-06-15 17:11 — strong-execute (claude-opus-4-8, fable-standin, relay-loop)

relay(hard): Phase 3 rehearsal-harness design (id:56c9) — round-trip gate + ordering specified, write path build-gated

## 2026-06-15 17:45 — strong-execute (claude-opus-4-8, fable-standin, relay-loop)

relay(hard): 0dfb decryption-failure observability — .meta/skipped.json manifest + opt-in --max-skip-rate gate (advisory default)

## 2026-06-22 16:25 — reviewer (claude-opus-4-8, fable-standin, relay-loop)

review CLEAN: lane-tag migration id:5cc5 verified (HARD — hands, gated); refreshed stale relay-contract pointer v2->v4; suite green; 0 open ROUTINE

## 2026-06-24 20:58 — reviewer (claude-opus-4-8, fable-standin, relay-loop)

Review: 1 gate-annotation commit (id:5cc5→[HARD — decision gate]); suite green, gaming/lint/doctor clean; 1 open item, 0 routine.

## 2026-07-01 23:27 — reviewer (claude-fable-5, relay-loop)

Fable recheck of Opus-standin ckpt: empty window, 21/21 tests green (0 skips), ids 0ad0/3c7c/6aad/0dfb re-verified; contract pointer v4→v6 + ARCHITECTURE Phase-2 drift fixed; only open item = human-gated 5cc5, routine_open=0 [id:0ad0,3c7c,6aad,0dfb]

## 2026-07-02 11:57 — reviewer (claude-fable-5, relay-loop)

Review: quiet window (1 apex ledger chore); 21/21 green (0 skips), gaming/lint/doctor/cross-ledger clean, pointer v6 current; fixed id:2449 conformance orphan (lint-ok, P4); only open item = human-gated 5cc5, routine_open=0 [id:2449,0ad0,3c7c,6aad,0dfb]

## 2026-07-11 13:20 — reviewer (claude-opus-4-8, fable-standin, relay-loop)

reviewer: ledger-only window (archive + tag-first lane migration) verified clean — tests green, gaming-scan/roadmap-lint/relay-doctor clean, pointer v6 current; routine_open=0

## 2026-10-24 18:16 -- handoff (claude-opus-5, fable-standin, relay-loop)

handoff C1-C4: docs refreshed (contract pointer v6->v26, 2 unrecorded ARCHITECTURE decisions, Radicale CLI in README), all 3 untagged TODO items settled (unpromoted-scan now 0), ckpt-tag migration id:451b promoted as [INPUT - access], Phase 3 write gate mechanized as a verified green guard, 5 @manual BDD scenarios, 2 REVIEW_ME boxes [id:96d7,e436,451b]

## 2026-10-24 18:41 -- reviewer (claude-opus-5, fable-standin, relay-loop)

review: handoff C1-C4 window verified clean (make test 23/23 green, 0 skips; BDD tier NOT RUN -- 10 @manual scenarios, no runner); gaming-scan/lint/cross-ledger clean, pointer v26 current; no closes in window; corrected id:451b's whole-namespace done-check (counted refs/relay/ckpt/*, already 1-not-0 before the migration) and boxed the write-gate's cmd/spike scope gap; routine_open=0 (both open items are owner lanes) [id:451b]

## 2026-11-25 -- handoff (claude-opus-5, relay-loop)

handoff C1-C5. C1: contract pointer v26 -> v28, plus two docs-drift fixes -- the
mechanized Phase 3 write gate (`cmd/backup/writegate_test.go`) was undocumented in both
CLAUDE.md and ARCHITECTURE.md, and the 2026-11-23 prior-art survey had no entry point
from CLAUDE.md. C2: both untagged TODO items settled, so unpromoted-scan.sh reports 0
surface rows -- id:6ee80a -> [INPUT - decision] (its research half already landed, the
remainder is an owner call), id:cbfe36 -> [HARD], promoted into ROADMAP.md under the same
token. C3: no red spec written, and the reason is on the record -- there are no [ROUTINE]
items, the only code-shaped work left is behind the Phase 3 build gate, and the new item's
deliverable is a document, so its done-check is structural per section plus a
no-code-change fence. C4: no new BDD scenarios (no new user-facing surface); one REVIEW_ME
box on the lane-triage judgment. C5: worked id:cbfe36 -- all four of its done-check
clauses run green, 10 external sources read, no code or dependency touched.
Friction: the C5 item is the one I specced myself minutes earlier, so the REVIEW_ME box
asking whether it deserved a strong session is now answered by spending one; the box stays
because the owner may want the opposite answer on the record. I also ticked id:cbfe36 in
both ledgers myself rather than leaving it to the driver: a handoff verdict does not reach
integrate's tick step, and an un-ticked finished item would be re-dispatched next round
against work already done.
refactor: none needed -- C5 added one document and changed no code, which is what the
fence in its own done-check asserts. [id:cbfe36,6ee80a]

## 2026-11-25 10:22 -- handoff (claude-opus-5, fable-standin, relay-loop)

handoff C1-C5: pointer v26->v28 + write-gate/prior-art docs drift fixed, both untagged TODO items settled (unpromoted-scan now 0 surface: 6ee80a -> [INPUT - decision], cbfe36 -> [HARD] promoted), C5 executed cbfe36 (Bridge-fork deep dive delivered, 4/4 done-check clauses green, no code change), 1 REVIEW_ME box [id:cbfe36,6ee80a]

## 2026-12-03 16:58 -- reviewer (claude-opus-5, fable-standin, relay-loop)

review: id:cbfe36 Bridge-fork deep dive verified genuinely green (4/4 done-check clauses re-run, clause 2's per-section citation check DEMONSTRATED red on a mutated copy, no .go/go.mod change in window, make test 46/46 + make build green, every repo-internal citation spot-checked); gaming-scan/lint/cross-ledger/orphan-scan clean, no reopens; BDD tier NOT RUN (10 @manual scenarios, no runner, needs live account); contract pointer refreshed v28->v29 and its body de-skilled; id:6ee80a's 405-char title now points at the survey's own ## Assessment; new TODO id:88b5b2 [INPUT - decision] carries the Bridge-fork adoption ruling so a recommendation cannot become a decision; relay-doctor 4 new (all TODO-grammar, ratchet INERT id:ddb9) / 188 persisting; routine_open=0 (both open ROADMAP items are owner lanes) [id:cbfe36,6ee80a,88b5b2] [id:cbfe36,6ee80a,88b5b2]
