# Prior-art check: roman-16/proton-cli (id:6ee80a)

Date: 2026-11-23. Source of the lead: routed:adb5 (various, 2026-11-10).
Read from GitHub (README, `docs/calendar`, `docs/contacts`, `docs/account`, `go.mod`,
`internal/proton/{client,fork}.go`, `internal/cli/hv.go`, `internal/app/app.go`); nothing was run.

## What it is

- MIT, Go, created 2026-04-14, last push 2026-11-16, 119 stars. One maintainer; the project
  takes bug reports and feature requests but **no pull requests**.
- Covers mail, drive, calendar, contacts, pass and meet behind one `proton <app> <collection> <verb>`
  CLI, with JSON/YAML output.
- **Its own API client**, built on `go-srp` and `gopenpgp/v3`. It does NOT use go-proton-api.
- All code is under `internal/`, so Go forbids importing it from another module. Reuse means
  shelling out to the binary or copying code (MIT allows the copy).

## Overlap with moresync

| Concern | proton-cli | moresync today |
|---|---|---|
| Contacts read | `contacts export --dest-dir` writes one `.vcf` per contact | `contacts/<uid>.vcf` plus a `.meta` sidecar with the raw cards |
| Calendar read | `calendar events export --all --dest-dir` writes one `.ics` **per calendar**; undecryptable events are skipped | one `.ics` per event UID, plus a sidecar with key packets; skips recorded in `.meta/skipped.json` |
| Contacts write | create/update/delete, vCard import matched by UID | none (Phase 3, build-gated) |
| Calendar write | create/update/delete/respond, attendees, rrule, ICS import matched by UID ("participants are left out" on import) | none (Phase 3, build-gated) |
| Human verification | prints the verify.proton.me URL, waits for Enter; `PROTON_VERIFIED` env passes in a pre-solved token for unattended runs | opens the verify page Bridge-style (id:8a9e) |
| App version | `x-pm-appversion: Other`, UA `proton-cli/<ver>` | `Other_<SemVer>` |
| Key password at rest | wrapped with a local key that is registered at Proton (`localkey.Put`); no OS keyring | OS keyring (`secrets.go`) |
| QR sign-in | implemented: `GET/POST /auth/v4/sessions/forks`, with ChildClientID = its own app version (`Other`); the docs say it works | investigated and parked (id:761e, id:96d7): we concluded it needed an allowlisted ChildClientID |

## Assessment (a recommendation, not a decision)

1. **Do not replace the moresync client with it.** Phase 1's value is the standards-only tree
   with per-UID files, ciphertext sidecars and the skip manifest. proton-cli's export gives one
   file per calendar and has no sidecars, so we would still need our own decrypt path. Its
   gopenpgp v3 also conflicts with our v2 pin (go-proton-api fork). Shelling out would add a
   dependency on a single-maintainer, no-PR project.
2. **Best use: reference implementation for the Phase 3 write endpoints.** It drives calendar
   and contact create/update/delete through raw API calls, which go-proton-api does not offer
   for calendar writes. When the rehearsal harness (id:e436) opens, read its
   `internal/service/{calendar,contacts}` before reverse-engineering the web client.
   Shelling out to `proton ... import` as the write path is possible but couples to its UX and
   output formats.
3. **Cheap optional win: a cross-check oracle.** A manual runbook step could diff
   `proton contacts export` against `contacts/` to catch silent decrypt gaps. It is not worth
   automating.
4. **Evidence that may reopen the parked QR item (id:96d7).** proton-cli claims working QR
   sign-in with `ChildClientID=Other`. That contradicts the 2026-06-05 conclusion that a
   third-party client needs an allowlisted ChildClientID. The reopen trigger (first external
   user) has not fired, so this is noted, not acted on. To verify it, run `proton account login --qr`
   against the real account once.
5. **Related prior art surfaced in the same search** (see the Bridge-fork item, id:cbfe36):
   `develonrails/carbonate` (MIT, Go, on go-proton-api, CalDAV+CardDAV with writes),
   `Barben360/proton-calendar-bridge` (MIT, Go, CalDAV read/write plus MCP),
   `WentTheFox/caloxide` (MIT, CalDAV). Both carbonate and proton-calendar-bridge are much
   closer to Phase 2/3 than proton-cli is.
