# Human review queue <!-- budget: 15 min -->

Judgment calls encoded in red tests — confirm or correct the interpretation.
Max ~10 open boxes; the reviewer prunes resolved ones each review turn.

Resolved earlier: the two id:0ad0 sanitize judgment calls were confirmed by the
user 2026-06-13 (neutralize-but-keep; dot-only/whitespace-only UIDs collapse to
`unknown`) and have been pruned — the implementation and tests are green and match.

- [ ] **Did I park the right two items, and is `@owner-gated` the right shape?**
  Handoff 2026-10-24 had to settle three untagged TODO items, and two of them it
  PARKED rather than laned: id:96d7 (QR-login spike, reopen trigger "a first
  external user") and id:e436 (Phase 3 write path, reopen trigger "a throwaway
  test account"). The judgment: both triggers are events only you can declare, so
  neither is an `[INPUT - decision]` question anyone can answer today, and leaving
  them untagged would have re-classified this repo as `handoff` every round
  forever. The cost of the call: a parked item is invisible to the relay's
  backlog scans by design, so if you were treating either as live near-term work,
  parking is wrong and it will now sit silent. Say the word and either becomes
  `[INPUT - decision]` with the concrete question written in.

- [ ] **Is `cmd/backup/writegate_test.go` enforcing your gate or freezing a
  shape you did not choose?** It is a GREEN guard (nothing was deleted to
  manufacture a red), so per the handoff rule it needs your confirmation rather
  than a silent pass. It fails the suite if any non-test file in `cmd/backup`
  calls a Proton contact/calendar mutation method, which mechanizes
  ARCHITECTURE.md's prose Phase 3 gate. Two judgment calls inside it:
  (a) the detector is keyed on verb + Proton domain noun
  (`Create|Update|Delete|Put|Patch|Post|Import|Upload` × `Contact|Calendar|
  Event|Label…`), chosen because a verb-only pattern flags `os.Create` and the
  keyring's `Delete` and would be deleted rather than obeyed — the cost is that a
  write method named outside that family slips through;
  (b) the exit protocol is "delete this file in the same commit that lands the
  rehearsal harness", so opening the gate is a visible reviewed act. If you would
  rather the gate open by flipping an allow-list inside the test, say so — that is
  a different trade (quieter diff, easier to flip by accident).

- [ ] **Should the Phase 3 write gate cover `cmd/spike` too?** (review 2026-10-24)
  `writegate_test.go` scans only non-test `.go` files under `cmd/backup`
  (`filepath.Join(repoRoot(t), "cmd", "backup")`, line 74). ARCHITECTURE.md's gate
  prose is repo-wide -- "No write path is built until that harness is green" -- and
  `cmd/spike` is 506 lines that hold the live authenticated session (`session.go`,
  `captcha.go`), so a copy-pasted go-proton-api write example lands there unflagged.
  Verified today: `grep -rnE '(Create|Update|Delete|Put|Patch|Post|Import|Upload)(Contact|Calendar|Event|Label)' --include='*.go' cmd/`
  excluding tests matches nothing, so widening the scan would be green on arrival and
  costs ~3 lines (walk `cmd/*/` instead of `cmd/backup`, keep the `scanned < 3`
  fixture-sanity floor). The reason it is a question and not a reviewer fix: CLAUDE.md
  records `cmd/spike` as "the original decrypt proof-of-concept, kept for reference; it
  is not part of the shipped product", so you may intend the spike to stay free to
  probe a write call. Say which, and it is a one-commit follow-up either way.

- [ ] **Is the Bridge-fork deep dive (id:cbfe36) worth a strong session, and is
  `[HARD]` the right lane?** Handoff 2026-11-25 had to settle two untagged TODO
  items and laned them differently. id:6ee80a was easy: its research already
  landed (docs/research/2026-11-23-proton-cli-prior-art.md), so what is left is
  your call and it became `[INPUT - decision]`. id:cbfe36 is the judgment one. I
  read it as researchable TODAY -- licence reading, upstream-cost reading, and
  three existing MIT Go projects to check -- so I promoted it as `[HARD]` with a
  document deliverable rather than asking you a question you have no evidence
  for yet. The cost of that call: a strong (Opus-tier) session gets spent on
  licence and prior-art research for an option you may have no appetite for, and
  the result is still only a recommendation you then have to rule on. If you
  already know you will not fork GPL-3.0 Bridge code, say so and the item should
  be parked instead -- that saves the whole session. Separately, the survey's QR
  sign-in finding (proton-cli claims it works with `ChildClientID=Other`,
  against the 2026-06-05 conclusion) is written into id:6ee80a as something for
  you to rule on; I did NOT unpark id:96d7 on it, because its reopen trigger is
  a first external user and that has not happened.
  **Reviewer note 2026-12-03:** the "say so and the item should be parked instead -- that
  saves the whole session" half is now moot -- the session was already spent inside the
  same handoff (C5), and this review verified the deliverable green: all four done-check
  clauses re-run, clause 2's per-section citation check demonstrated red on a mutated
  copy, no `.go` / `go.mod` change in the window, `make test` 46/46 with 0 skips, and
  every repo-internal citation in the document spot-checked (go.mod pins, MIT `LICENSE`,
  2,292 lines under `cmd/`, the 9101 retry, the `writegate_test.go` scope line, the
  ARCHITECTURE.md gate prose). What is still live here is only the lane judgment for the
  record. The adoption ruling the document asks for now has its own item, id:88b5b2, so
  the recommendation cannot quietly become a decision or evaporate.

- [ ] **TODO.md grammar findings on the two items added this window** (review 2026-12-03,
  relay-doctor 4b: 4 new, all of this class). I resolved the open one without guessing
  intent: id:6ee80a's 405-char title restated the survey's own three recommendations, so
  it now points at `docs/research/2026-11-23-proton-cli-prior-art.md` "## Assessment"
  instead (the source, which cannot drift from itself) -- the question you are being
  asked is unchanged, only the restatement is gone. The other two findings sit on
  id:cbfe36's now-closed `[x]` line and clear themselves when the archive pass moves it,
  so I did not rewrite a closed item's text. Worth knowing either way: this repo's
  grammar ratchet is INERT (no `grammar-baseline.txt`, persisting id:ddb9), so every
  grammar finding here reports unratcheted and none of them can go red on a regression.

- [ ] **188 persisting relay-doctor findings present (not re-boxed); revisit when convenient** -- updated 2026-12-03; ids: id:5cc5, id:ddb9, id:2d17, id:96d7, id:d407, id:56c9, id:6aad, id:e436, id:451b, id:ba95, id:6065, id:9298, id:1eca, id:2e1f, id:ff9f, id:6d47, id:ee573c, id:7739d6, id:d67f, id:726d, id:1c35, id:4194f5, id:a7652e, id:62bb, id:eadb, id:0a0b, id:d14465, id:3f7e, id:5761, id:4ae4f3, id:cba1, id:3519bd, id:de8d, id:1581b5, id:4f21, id:14c1, id:678e, id:ceaa8a, id:2c88, id:04d6; 98 without an id; see them in full: `~/.claude/skills/relay/scripts/relay-doctor.sh "$(pwd)"` (review.md 4b, owner-ratified 2026-10-08, decision 33) <!-- relay-doctor-persisting -->
