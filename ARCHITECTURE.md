# Architecture — proton-moresync

Design decisions for the Proton contacts + calendar backup CLI, each with the
rationale and the alternatives that were rejected. The narrative log of *how* the
decryption was figured out lives in `docs/meeting-notes/`; this file records *what*
was decided and *why*.

## Scope: the "mbsync role" only

**Decision.** This tool fetches, decrypts, and writes standard `.vcf`/`.ics` files
plus Proton-specific `.meta/` sidecars. It does NOT ingest, index, search, or sync
back.

**Rationale.** Mirrors the existing mail setup (`protonmail-bridge` + `mbsync` produce
a maildir; downstream tools consume it). One job, done well, with a stable on-disk
contract that any consumer can read. Keeps the dependency surface (and the blast
radius of a bug) small.

**Rejected.** (a) A monolithic "Proton everything" tool — too broad, couples
unrelated failure domains. (b) Writing directly into the downstream corpus tool's
format — would couple this repo's release cadence to the consumer and leak
Proton-specifics into a foreign schema.

## Output contract: standards-only files + out-of-band sidecars

**Decision.** `.vcf` (RFC 6350) and `.ics` (RFC 5545) files contain ONLY standard
fields — no Proton extensions inline. All Proton-specific data (object IDs, raw
encrypted card/event ciphertext, version) lives in parallel `.meta/**.json` sidecars.
Filenames are the standard vCard/iCal `UID`.

**Rationale.** The `.vcf`/`.ics` files must be loadable by any standards-compliant
client (DAVx5, Thunderbird, Apple Contacts) with zero surprises. Keeping ciphertext
in sidecars means a future Phase-3 two-way sync can re-derive the exact Proton
payload without re-deriving it from the lossy standard rendering. The `UID`-as-
filename gives a stable identity and idempotent re-runs (same object → same file →
no spurious git churn).

**Rejected.** (a) Embedding Proton `X-PM-*` fields inline — breaks non-Proton clients
and pollutes the canonical files. (b) A single combined database (sqlite) — defeats
the git-versioned, human-diffable, client-readable goal. (c) Hashes as filenames —
opaque, breaks idempotence when an object's content changes but identity does not.

## Idempotent git-versioned tree

**Decision.** The output directory is its own git repo. The runner
(`proton-backup-sync.sh`) commits only when `git status --porcelain` shows changes,
and pushes only when an SSH key is loaded (`BatchMode=yes`, never blocks).

**Rationale.** Daily unattended timer runs must never prompt, never produce empty
commits, and never hang on a missing SSH agent. The commit history becomes a natural
audit trail of what changed in the Proton account over time.

**Rejected.** Always-commit-with-timestamp — produces noise commits on no-op runs and
makes "did anything actually change?" hard to answer.

## Auth: SRP + 2FA via go-proton-api, session persisted in the OS keyring

**Decision.** Use the official `go-proton-api` (Bridge library) for SRP/2FA. Persist
`uid` + `refresh_token` + `salted_key_pass` + `mailbox_pass` in the OS keyring
(`zalando/go-keyring`, service `proton-moresync`). A legacy plaintext
`session.json` is migrated into the keyring once, then deleted.

**Rationale.** The hard part of Proton is the crypto, and go-proton-api is the
maintained reference — re-implementing SRP is a security liability. Keyring storage
lets the daily timer run fully unattended after a one-time interactive login.
Storing the salted passphrase (not just the password) lets the happy path skip a
`GetSalts` network call and key re-derivation entirely.

**Rejected.** (a) Plaintext session file (the migrated-from state) — secrets at rest
on disk. (b) Re-deriving the salted passphrase every run — extra network round-trip
and slower; only used as the fallback when the stored passphrase fails (key
rotation). (c) Hand-rolling SRP from the WebClients TypeScript — security risk, large
surface, no payoff over the official library.

## CAPTCHA / human-verification: manual one-time composite-token capture

**Decision.** On an HV challenge, open `verify.proton.me` via `xdg-open` and walk the
user through a DevTools console snippet that captures the composite token
(`hvToken:prefix+hcaptchaResponse`), which is then pasted back at the prompt. Session
persistence makes this a one-time event.

**Rationale.** Proton's CAPTCHA iframe sets `frame-ancestors` CSP that blocks
embedding (see meeting note `2026-06-03-1614-captcha-frame-ancestors-wall.md`), so
the token cannot be intercepted by a hosted proxy. A bare `hvToken` is rejected — the
composite token is mandatory. Because the refreshed session is reused, the user only
ever does this on the first login from a new client.

**Rejected.** (a) Embedded webview / headless chromedp automation — fragile against
Proton CSP and hCaptcha bot-detection; high maintenance. (b) Intercepting the token
via a local proxy — blocked by `frame-ancestors`. Both were investigated and shelved
(see meeting notes `2026-06-03-1447` and `2026-06-04-0843`).

## Calendar decryption: inline `decryptPart`, not `CalendarEventPart.Decode`

**Decision.** Decrypt each event part with a local `decryptPart` helper rather than
the upstream `CalendarEventPart.Decode`.

**Rationale.** The upstream `Decode` uses a **value receiver**, so the decrypted data
it assigns is discarded when the method returns — it silently yields nothing. The
local helper replicates the (otherwise turnkey) logic: key-packet split-message
decrypt under the calendar keyring, optional detached-signature verify under the
address keyring.

**Rejected.** Patching/forking go-proton-api for this one method — heavier than a
~30-line local helper and adds a fork to maintain.

## Partial backups are observable, not fatal (id:0dfb)

**Decision.** An object that fails to decrypt or verify is SKIPPED, recorded in
`.meta/skipped.json` (`{total, entries:[{kind,id,reason}]}`), and the run continues.
The manifest is REMOVED on a clean run, so its mere presence means "the last backup was
partial". `--max-skip-rate F` turns the skip fraction into an exit code; the default
`1.0` is advisory and never trips. See `cmd/backup/skiplog.go`.

**Rationale.** A key rotation can make a handful of old objects undecryptable forever.
Aborting the whole backup on the first such object would mean no backup at all, while
skipping silently would mean a backup that LOOKS complete. The presence-means-partial
file keeps "degraded" distinguishable from "fine" without a log scrape, and the rate
flag lets an unattended timer choose its own threshold for alerting.

**Rejected.** (a) Fail the run on any skip — a single stale object would permanently
break the daily timer. (b) Count skips only in stdout — the systemd timer would have to
parse log text, and a clean run would leave no evidence either way. (c) Default
`--max-skip-rate` to something strict — a tool whose default breaks on first key
rotation gets disabled by its user, so the strictness is opt-in.

## Phase 2 serving: a SEPARATE Radicale collection root (id:6aad)

**Decision.** `gen-radicale-collections` writes a second directory tree that REFERENCES
the backup tree: one address-book collection for `contacts/`, one calendar collection per
`calendar/<cal-id>/`, with the `.Radicale.props` markers living in that collection root
only. The canonical git-versioned backup tree stays byte-unchanged. Radicale is served
read-only on localhost from its own service; the backup timer opens no port and starts no
daemon. See `docs/meeting-notes/2026-06-15-1623-phase2-readonly-live-view.md`.

**Rationale.** The output contract above promises a standards-only tree whose history is
the user's backup. Server-private bookkeeping in that tree would be committed into the
backup history and would make the files non-vanilla, which is the thing the output
contract exists to prevent. A referencing root keeps server state entirely outside the
artifact being preserved, and keeps "serving" a separate failure domain from "backing
up". `radicale_test.go` pins both invariants.

**Rejected.** (a) Writing `.Radicale.props` into the backup tree and treating the
standards-only contract as tolerating server-private markers — rejected in favour of the
separate referencing root. (b) vdirsyncer as the Phase 2 serving path — reclassified to
Phase 3, since it is a two-way sync tool and Phase 2 is read-only by definition; DAVx5
is a consumer client, not part of this repo.

## QR-login / session-fork: deferred, adoption-gated

**Decision.** The QR / session-fork login flow (`auth/v4/sessions/forks`) is
investigated and documented but NOT built. Reopen trigger: the first external user.

**Rationale.** Session-fork would eliminate the CAPTCHA bootstrap entirely, but it is
gated on an allowlisted `ChildClientID` that third-party clients do not have, and is
absent from go-proton-api v0.4.x. For a single-user backup tool the one-time CAPTCHA
is a tolerable cost; the work only pays off once there is a user who cannot do the
console-JS bootstrap. See `docs/meeting-notes/2026-06-05-1144-qr-login-session-fork.md`.

**Rejected (for now).** Building the fork flow speculatively — no payoff without an
allowlisted client ID and no current second user.

## Phasing

| Phase | Status | Description |
|-------|--------|-------------|
| Spike | done | End-to-end decrypt proof (contacts + calendar), session persisted. |
| 1 | done | Read-only backup — full fetch+decrypt to git-versioned tree. |
| 2 | in progress | Read-only live view via **Radicale** (decided 2026-06-15; vdirsyncer reclassified to Phase 3, DAVx5 = consumer client). Collection adapter shipped (`cmd/backup/radicale.go`, id:6aad); serving it is a manual runbook step. |
| 3 | north star | Two-way sync; gated on a rehearsal round-trip against a test account; contacts-write before calendar-write. |

**Rationale for the gate.** Two-way sync can corrupt a live Proton account; it is
not attempted until a throwaway test account proves the round-trip (read → modify →
write → read-back-identical). Contacts-write lands before calendar-write because the
contact card model is simpler and lower-risk than the calendar key-packet model.

**Gate spec (design-complete, build-gated).** The rehearsal round-trip protocol,
its pass/fail criteria (semantic field-set equality on the object under test modulo a
reviewed allow-changed list; byte-identical bystander sidecars; re-fetched object still
decrypts and verifies), the write-step-must-re-encrypt-not-replay rule, the throwaway
test-account isolation (distinct `proton-moresync-rehearsal` keyring service; live
round-trip `@manual`), the contacts-before-calendar ordering justification, and the
modify-only scope fence (create/delete out) are specified in
`docs/meeting-notes/2026-06-15-1707-phase3-rehearsal-harness.md` (id:56c9). No write
path is built until that harness is green against a disposable account; reopen trigger =
a throwaway test account exists and Phase 3 write-back is wanted.

**Gate enforcement: a test, not prose (handoff 2026-10-24).** `cmd/backup/writegate_test.go`
fails the suite when any non-test `.go` file under `cmd/backup` calls a Proton
contact/calendar mutation method, so the gate above cannot be crossed by an executor who
never read this file. The detector is keyed on verb AND Proton domain noun because a
verb-only pattern flags `os.Create` and the keyring's `Delete`, and a guard that fires on
innocent code gets deleted rather than obeyed; the cost of that choice is that a write
method named outside the noun family slips through. The exit protocol is to DELETE the test
file in the same commit that lands the rehearsal harness.

**Rejected.** (a) Leaving the gate as prose only — it had already been prose for months
while nothing checked it. (b) Opening the gate by flipping an allow-list inside the test
rather than deleting the file — a quieter diff, which is precisely the problem: the gate
exists to make a write path a visible, reviewed act. (c) Scanning the whole repo today —
`cmd/spike` is the decrypt proof-of-concept rather than shipped product, so whether it is
in scope is an owner question, open in `REVIEW_ME.md`.
