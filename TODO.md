# proton-moresync TODO

## Current

- Relay: 2 open ROADMAP items <!-- lint-ok: relay ROADMAP summary line, not a work item --> <!-- id:2449 -->

- [ ] @owner-gated **QR-login / session-fork spike.** Parked: reopen trigger is a first external user. Plan and rationale in docs/meeting-notes/2026-06-05-1144-qr-login-session-fork.md; ROADMAP id:5cc5. <!-- id:96d7 -->

- [ ] @owner-gated **Phase 3 write path.** Parked: reopen trigger is a throwaway test account. Gate spec is design-complete in ARCHITECTURE.md; design items id:d407 and id:56c9 closed, Phase 2 built (id:6aad). <!-- id:e436 -->

- [ ] [INPUT - access] [INBOUND routed:b32c from dotclaude-skills 2026-10-01] Migrate 14 legacy checkpoint tags into refs/relay/ckpt and delete them on github. Commands + done-check: ROADMAP.md id:451b. <!-- id:451b -->

- [ ] [INPUT - decision] [INBOUND routed:adb5 from various 2026-11-10] **Prior-art call: roman-16/proton-cli.** Rule on the four points under "## Assessment" in docs/research/2026-11-23-proton-cli-prior-art.md, incl. the QR claim contradicting parked id:96d7. <!-- id:6ee80a -->

- [x] [HARD] **Deep dive: fork Proton Mail Bridge for a local CalDAV/CardDAV passthrough?** Licensing (GPL-3.0 Bridge vs this repo's MIT, separate repo or not), upstream rebase cost, sharing one login/session with mail, relation to the Phase 2 Radicale adapter and the build-gated Phase 3 write path (id:e436), and whether carbonate / proton-calendar-bridge / caloxide already do it. Spec: ROADMAP.md id:cbfe36. <!-- id:cbfe36 -->

- [ ] [INPUT - decision] **Bridge-fork adoption call.** Rule on the four ranked options in docs/research/2026-11-25-bridge-fork-caldav-passthrough.md (from id:cbfe36, verified 2026-12-03); a recommendation, not a decision. <!-- id:88b5b2 -->

## Done
