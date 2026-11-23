# proton-moresync TODO

## Current

- Relay: 2 open ROADMAP items <!-- lint-ok: relay ROADMAP summary line, not a work item --> <!-- id:2449 -->

- [ ] @owner-gated **QR-login / session-fork spike.** Parked: reopen trigger is a first external user. Plan and rationale in docs/meeting-notes/2026-06-05-1144-qr-login-session-fork.md; ROADMAP id:5cc5. <!-- id:96d7 -->

- [ ] @owner-gated **Phase 3 write path.** Parked: reopen trigger is a throwaway test account. Gate spec is design-complete in ARCHITECTURE.md; design items id:d407 and id:56c9 closed, Phase 2 built (id:6aad). <!-- id:e436 -->

- [ ] [INPUT - access] [INBOUND routed:b32c from dotclaude-skills 2026-10-01] Migrate 14 legacy checkpoint tags into refs/relay/ckpt and delete them on github. Commands + done-check: ROADMAP.md id:451b. <!-- id:451b -->

- [ ] [INBOUND routed:adb5 from various 2026-11-10] **Prior-art check: roman-16/proton-cli.** The 2026-05-29 scoping scan missed it (MIT, Go; mail/calendar/contacts/drive/pass, calendar event create/update/delete, created 2026-04-14). Assess whether it could replace or simplify parts of the Proton client in cmd/backup, or serve as the Phase 3 write path (still build-gated on the rehearsal harness, id:e436). Source: ~/src/various/docs/meeting-notes/2026-11-10-1718-gapless-childcare-calendars.md -- Researched 2026-11-23, see docs/research/2026-11-23-proton-cli-prior-art.md. Recommendation (awaiting owner call): do not replace our client; use it as the reference for Phase 3 write endpoints; optional manual cross-check oracle. Side finding: it claims working QR sign-in with ChildClientID=Other, which may weaken the parked QR item id:96d7. <!-- id:6ee80a -->

- [ ] **Deep dive: fork Proton Mail Bridge to also serve a local CalDAV/CardDAV passthrough (later Drive etc.).** Questions: GPL-3.0 (Bridge) vs this repo's MIT, and whether a fork is a separate repo; cost of rebasing on upstream; whether to share one login/session with mail; how this relates to the Phase 2 read-only Radicale adapter and the build-gated Phase 3 write path (id:e436); and whether existing MIT Go bridges already do it (develonrails/carbonate: CalDAV+CardDAV with writes on go-proton-api; Barben360/proton-calendar-bridge: CalDAV+MCP; WentTheFox/caloxide). Preliminary notes: docs/research/2026-11-23-proton-cli-prior-art.md item 5. <!-- id:cbfe36 -->

## Done
