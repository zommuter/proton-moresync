# Deep dive: fork Proton Mail Bridge for a local CalDAV/CardDAV passthrough? (id:cbfe36)

Date: 2026-11-25. Lead: `docs/research/2026-11-23-proton-cli-prior-art.md` item 5
(inbound routed:adb5). Read from GitHub and from this repo's own `go.mod`; nothing
was run against a live Proton account, and no code or dependency here was changed.

**The finding that reshapes the question, stated first:** Proton Mail Bridge has no
calendar or contacts support at all, and it builds on the SAME libraries this repo
already uses directly -- `github.com/ProtonMail/go-proton-api` and
`github.com/ProtonMail/gopenpgp/v2 v2.10.0-proton`, identical to our pin
(https://raw.githubusercontent.com/ProtonMail/proton-bridge/master/go.mod vs our
`go.mod`). So a "fork Bridge to also serve DAV" project would write the entire
CalDAV/CardDAV layer from scratch inside a GPL-3.0 tree, in exchange for plumbing
(auth, keychain, autostart, an IMAP server) that we either already have or do not want.
The fork is not a shortcut to the feature; it is the feature plus a licence change.

## Licensing

- Bridge is GPL-3.0-or-later: "Proton Mail Bridge is free software: you can
  redistribute it and/or modify it ... either version 3 of the License, or (at your
  option) any later version", Copyright 2022 Proton AG
  (https://raw.githubusercontent.com/ProtonMail/proton-bridge/master/COPYING_NOTES.md;
  the repository sidebar also states "GPL-3.0 license").
- This repo is MIT (`LICENSE`). A fork of Bridge is a derivative work of GPL-3.0 code,
  so the fork and anything distributed as one work with it must be offered under
  GPL-3.0-or-later. MIT is GPL-compatible in one direction only: our MIT code can be
  taken INTO a GPL work, but Bridge's GPL code cannot come into this MIT repo without
  relicensing what it is combined with.
- Practical consequence for repo layout: a Bridge fork must be a SEPARATE repository
  under GPL-3.0. Vendoring it here, or adding it as a module this binary links, would
  make the combined `./backup` binary GPL-3.0 and would make this repo's MIT headline
  misleading. Keeping `proton-moresync` MIT and the fork separate is the only option
  that needs no relicensing decision from the owner.
- The reverse direction is cheap and already available: copying OUR code into a GPL
  fork is permitted by MIT, so a future fork can reuse `cmd/backup/radicale.go` and the
  decrypt helpers without any further permission.
- Caveat, stated because the cost of being wrong is high: this is a reading of the
  licence texts, not legal advice, and the question of whether a DAV server in the same
  process is "one work" is the classic GPL linking boundary. If the owner ever wants the
  fork path, that boundary is worth a careful second look before any code is written.

## Upstream rebase cost

- Bridge ships roughly one release every 3 to 4 weeks: v3.23.0 (04 Mar) through v3.27.2
  (06 Nov) is 10 releases in about 8 months, with monthly "Patch vulnerabilities"
  entries in the notes (https://github.com/ProtonMail/proton-bridge/releases). A fork
  that wants the security patches inherits that cadence as a standing rebase chore.
- The tree is large and almost entirely about mail: 3,037 commits on master, and the
  direct requirements include `ProtonMail/gluon` (the IMAP server), `emersion/go-imap`,
  `go-smtp`, `go-sasl`, a gRPC/protobuf frontend channel, `go-autostart`,
  `keybase/go-keychain` plus `docker-credential-helpers`, `go-libfido2`, `winhello`,
  and `getsentry/sentry-go` (go.mod, link above). None of that serves a DAV passthrough.
- Our own surface, by contrast, is 2,292 lines across `cmd/` (`find cmd -name '*.go' |
  xargs wc -l`). The asymmetry is the cost: we would carry a mail client's release
  treadmill to host a few hundred lines of DAV handler.
- The one genuine saving is auth plumbing -- SRP, 2FA, human verification, session
  refresh, OS-keychain storage -- and it is a saving we have already banked: this repo
  does all of that today through go-proton-api and `cmd/backup/secrets.go`, which is
  exactly what Bridge uses underneath.

## Session sharing with mail

- Bridge does not expose its session for reuse. It stores its credentials through its
  own keychain stack (`keybase/go-keychain` with a ProtonMail `replace`, plus
  `docker-credential-helpers` and `godbus/dbus` in go.mod, link above); there is no
  documented IPC for "hand me your Proton session", only the local IMAP/SMTP servers it
  starts for mail clients ("Bridge will initialize local IMAP/SMTP servers",
  https://github.com/ProtonMail/proton-bridge).
- Inside a fork, session sharing is free by construction: one process, one login, DAV
  and IMAP served from the same authenticated client. That, not code reuse, is the real
  attraction of the fork idea -- it would remove our second CAPTCHA bootstrap.
- What it would cost us here: this repo's session lives in the OS keyring under service
  `proton-moresync` (`cmd/backup/secrets.go`, ARCHITECTURE.md "Auth"), and the backup
  timer depends on being able to refresh it unattended. Two independent processes
  refreshing ONE Proton session is the hazard, and we have already met its symptom: the
  "Session 9101 (locked scope)" purge-and-fresh-login retry in `cmd/backup/main.go`
  (CLAUDE.md records it as expected, not fatal). carbonate reports the same single-owner
  constraint from the other side: "Each session file supports only one Proton account"
  (https://github.com/develonrails/carbonate).
- UNVERIFIED, and it matters: whether Proton rotates the refresh token on every refresh
  such that two processes sharing one session reliably evict each other. I did not test
  it and did not find it stated. Treat "share one login between the backup timer and a
  DAV server" as unproven rather than impossible; proving it needs a live account and
  belongs with the Phase 3 rehearsal harness, not with this item.

## Relation to Phase 2 and the Phase 3 gate

- A DAV passthrough that accepts client writes IS a Proton write path. ARCHITECTURE.md's
  gate is unconditional about that: "No write path is built until that harness is green
  against a disposable account" (ARCHITECTURE.md "Gate spec"), reopen trigger a throwaway
  test account (TODO id:e436). So the write half of a fork is out of reach today, and no
  amount of licence clarity changes that ordering.
- A READ-ONLY passthrough is reachable, and it is also the thing we already shipped by a
  cheaper route: `gen-radicale-collections` serves the backup tree read-only through
  Radicale from a separate collection root (ARCHITECTURE.md "Phase 2 serving: a SEPARATE
  Radicale collection root (id:6aad)", `cmd/backup/radicale.go`). A fork would replace a
  file-generator plus an off-the-shelf server with a bespoke server we maintain.
- The write gate's mechanical half would NOT catch a fork: `cmd/backup/writegate_test.go`
  scans non-test `.go` files under `cmd/backup` only, so code in a separate GPL fork repo
  is outside its scan by construction, as is `cmd/spike` (open question in `REVIEW_ME.md`).
  The gate would have to be re-established in the fork, by hand, or it would silently not
  apply -- a real cost of moving the work out of this repo.
- One structural difference worth keeping in view: Radicale serves the GIT-VERSIONED
  BACKUP TREE, so what a client reads is exactly what we preserved. A passthrough serves
  Proton live, which is a different product -- useful, but it stops being a backup, and
  the "backup history stays vanilla" invariant the output contract exists to protect no
  longer applies to it.

## Existing MIT Go prior art

All three are MIT, all three already do a large part of what the fork idea was for, and
none is a Bridge fork -- which is itself evidence that forking Bridge is not the natural
route to Proton DAV.

- `develonrails/carbonate` (https://github.com/develonrails/carbonate): MIT, Go, serves
  CalDAV at `/caldav/` and CardDAV at `/carddav/` on loopback with basic auth, and writes
  in both directions (events create/update/delete with attendees, RSVP and recurrence;
  calendars create/rename/recolour; contacts create/update/delete). It builds on
  go-proton-api with `go-webdav` as the DAV backend, and -- the detail that matters for our
  Phase 3 -- because go-proton-api "offers no calendar write endpoints" it calls Proton's
  sync endpoint directly. Self-described as "a work in progress, and not yet released",
  verified against a live account, 11 stars, 91 commits, no tags; depends on Proton's
  private API which "can break at any time". Closest match to this repo's stack by far:
  same client library, same crypto lineage, MIT, and it has already solved the calendar
  write problem we have not started.
- `Barben360/proton-calendar-bridge` (https://github.com/Barben360/proton-calendar-bridge):
  MIT, Go, CalDAV plus an MCP server, read AND write (create/edit/move/delete from
  Thunderbird; per-agent write scoping for MCP). Uses go-proton-api, go-srp and gopenpgp as
  libraries but keeps its own auth/key/calendar logic in `internal/proton`. Badged "early",
  6 stars, 66 commits. Documents Proton's own limits usefully: attendees and invitations
  rejected, recurrence COUNT <= 49 and UNTIL <= 2037-12-31, floating times and
  `RANGE=THISANDFUTURE` refused, at most 10 alarms. Note the `internal/` layout, the same
  import barrier the proton-cli survey found: reuse means copying, not importing.
- `WentTheFox/caloxide` (https://github.com/WentTheFox/caloxide): MIT, Go, CalDAV only
  (inherited CardDAV/IMAP code is "not maintained or tested"), read and write except
  recurring series with edited occurrences (HTTP 403). It does NOT use go-proton-api: it
  carries hydroxide's reverse-engineered client in-repo. 0 stars, 86 commits, one account's
  worth of testing, no push support so it polls every 30 s, and it explicitly warns not to
  treat its cache as a backup. Weakest of the three for our purposes, and its own README
  says to keep an ICS feed as fallback.
- Common to all three, and the honest counterweight to adopting any of them: each rides
  Proton's private API, each is a single-maintainer early-stage project, and none offers
  the standards-only per-UID tree with ciphertext sidecars that Phase 1 exists to produce.

## Recommendation (not a decision)

Ranked, each with the weakness that could sink it. Adoption is the owner's call; this
item neither forks nor adopts anything.

1. **Do not fork Proton Mail Bridge. Keep Radicale for Phase 2.** The fork buys plumbing
   we already have (same go-proton-api, same gopenpgp v2 pin), costs a GPL-3.0
   relicensing of whatever it is combined with plus a 3-to-4-week rebase treadmill on a
   3,037-commit mail client, and still leaves the whole DAV layer to write. Weakness: it
   forgoes the one real prize, a single Proton login shared with mail, which would remove
   our CAPTCHA bootstrap for good.
2. **When Phase 3 opens, read `carbonate` first; consider adopting it rather than
   building our own write path.** It is MIT, on our exact client library, and has already
   solved calendar writes via Proton's sync endpoint, which go-proton-api does not expose.
   Weaknesses: unreleased and single-maintainer; adopting it means trusting someone else's
   write path against a live account, which is precisely what our rehearsal harness
   (id:e436) exists to refuse to do on trust. Read-then-decide, not adopt-then-test.
3. **If the shared-session prize is what the owner actually wants, treat it as its own
   question, not as a fork.** The open sub-question is whether two processes can share one
   Proton session at all (UNVERIFIED above). That is answerable with a throwaway account
   in an afternoon, and it gates the fork's only unique benefit. Weakness: it needs the
   same live test account as Phase 3, so it cannot be answered unattended today.
4. **Do nothing and revisit when carbonate tags a release.** Cheapest option; the field is
   moving fast enough (three MIT projects within the year) that waiting is a real
   strategy. Weakness: "wait" has no trigger unless the owner sets one, and an item
   without a trigger is how this question came back twice already.

What I did NOT do, deliberately: no `go.mod` edit, no vendoring, no new sub-command, no
Proton write call anywhere in `cmd/`; and I did not unpark id:96d7 on the session-sharing
evidence, since its reopen trigger (a first external user) has not fired.
