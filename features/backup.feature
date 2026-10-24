# @manual — these scenarios require a live Proton account, the OS keyring, and an
# interactive browser for the first-run CAPTCHA. They cannot run headless in CI;
# a human runs them per docs/proton-backup-runbook.md and ticks each step.

Feature: Proton contacts + calendar backup CLI
  As a Proton user
  I want `./backup` to fetch and decrypt my contacts and calendar
  So that I have a git-versioned, client-readable backup tree

  @manual
  Scenario: First-run interactive login with CAPTCHA
    Given a clean machine with no proton-moresync keyring entries
    And the environment variable PROTON_USER set to my Proton address
    When I run "./backup --output-dir ~/proton-backup"
    Then I am prompted for my mailbox password
    And a browser opens at verify.proton.me for the CAPTCHA
    And after I paste the composite token the login succeeds
    And the session secrets are written to the OS keyring
    And the command prints "backup complete"

  # verified-by: proton-backup.timer — runs `./backup </dev/null` unattended daily;
  # user-verified 2026-06-04 (id:8a70). Covered, not pending.
  @manual @verified
  Scenario: Unattended re-run reuses the persisted session
    Given a previous successful run has populated the keyring
    When I run "./backup --output-dir ~/proton-backup </dev/null"
    Then no password or CAPTCHA prompt appears
    And the command prints "session reused"
    And the command prints "backup complete" with a zero exit code

  @manual
  Scenario: Backup tree contains standards-only files plus sidecars
    Given a successful backup run
    Then every "contacts/<uid>.vcf" file parses as RFC 6350 in a standard client
    And every "calendar/<cal-id>/<uid>.ics" file parses as RFC 5545
    And no .vcf or .ics file contains a Proton-specific "X-PM-" field
    And ".meta/contacts/<uid>.json" holds proton_id, cards, and version
    And ".meta/calendar/<cal-id>/<uid>.json" holds the key packets and parts

  @manual
  Scenario: Re-running is idempotent (no spurious commits)
    Given a successful backup run that was committed in the tree's git repo
    When I run the backup again with no account changes
    And the runner script proton-backup-sync.sh commits the tree
    Then "git status --porcelain" shows no changes
    And no new commit is created

  @manual
  Scenario: Locked session (9101) self-recovers
    Given the keyring holds a session whose scope has been locked by Proton
    When I run "./backup --output-dir ~/proton-backup"
    Then the tool prints "session locked — reconnecting with fresh login"
    And it re-derives keys and completes the backup

  @manual
  Scenario: A partial backup is visible without reading the log
    Given an account holding at least one object that no current key can decrypt
    When I run "./backup --output-dir ~/proton-backup"
    Then the command exits zero
    And the final line reports a non-zero skipped count
    And ".meta/skipped.json" exists and names each skipped object with a reason
    When those objects become decryptable again and I re-run the backup
    Then ".meta/skipped.json" no longer exists
    And its absence is what tells me the last backup was complete

  @manual
  Scenario: A skip rate above the threshold fails the unattended run loudly
    Given an account where more than 5 percent of objects fail to decrypt
    When the timer runs "./backup --output-dir ~/proton-backup --max-skip-rate 0.05"
    Then the command exits non-zero
    And "systemctl --user status proton-backup.service" shows the unit as failed

  # Phase 2, read-only live view. The generator itself is covered headlessly by
  # cmd/backup/radicale_test.go; what needs a human is the serving half -- a real
  # CardDAV/CalDAV client against a running Radicale.
  @manual
  Scenario: Generating a Radicale collection root leaves the backup tree untouched
    Given a successful backup run committed in ~/proton-backup
    When I run "./backup gen-radicale-collections --backup-dir ~/proton-backup --collection-root ~/.local/share/radicale/collections"
    Then "git -C ~/proton-backup status --porcelain" shows no changes
    And no ".Radicale.props" file exists anywhere under ~/proton-backup
    And the collection root holds one address-book collection for contacts
    And one calendar collection per calendar id

  @manual
  Scenario: A CardDAV/CalDAV client reads the backup read-only
    Given Radicale is running on localhost with the read-only config from the runbook
    And it is started as its own service, not by proton-backup.service
    When I add the localhost collection in DAVx5 or Thunderbird
    Then my contacts and calendar events appear in the client
    And an edit attempted from the client is rejected by the server
    And "git -C ~/proton-backup status --porcelain" still shows no changes

  @manual
  Scenario: The backup timer serves nothing
    Given the proton-backup timer is enabled and has fired
    When I run "ss -ltnp" during and after the run
    Then no port is opened by proton-backup.service
    And no Radicale process was started by it
