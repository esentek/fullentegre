# ADR-0031 — Backup

- **Status:** Accepted
- **Date:** 2026-11-29
- **Decision-maker:** Software developer
- **Related:** [ADR-0016](0016-veritabani.md), [ADR-0022](0022-kimlik-bilgisi.md)

## Context

The application runs on a single office computer. The database on that computer
holds the following:

```
all orders · customer information · product catalog
marketplace API keys · invoice records
```

And the following can happen to that computer: the disk fails, ransomware
encrypts it, it is stolen, it burns, someone deletes something by accident.

This is the single biggest risk of the project. It does not matter how clean the
architecture is; when the disk dies, everything is gone.

PostgreSQL has a ready-made tool: `pg_dump` writes the entire database to a
single file.

There is one more rule to be aware of: **an untested backup is not a backup.**
Taking backups for months and finding out that the file is corrupt at the moment
of need is a common situation.

## Decision

```
1  Reminder in the panel:  "Last backup was taken 7 days ago.  [Take Backup]"
2  The button is pressed  ->  an encrypted backup file is produced
                             the save dialog opens, the user puts it on an external disk
3  The system records the time of the last backup, and reminds based on that
```

**The file is encrypted.** It contains marketplace API keys
([ADR-0022](0022-kimlik-bilgisi.md)); encryption is done with the same standard
library method.

**Readability check after production.** `pg_restore --list` verifies that the
file is intact. If a corrupt file was produced, it is reported at that moment,
not six months later. This is not a full restore attempt, only an integrity
check.

**Not included:** nightly automatic backup, external disk detection, automatic
copying, cloud.

## Why not the alternatives

### Cloud storage (Google Drive, Dropbox, S3)

This was the recommended solution. Automatic, not forgotten, off-site. Because it
goes encrypted, the provider cannot see the content.

Rejected: the monthly fee, and not wanting the data to leave the company. The
backup will be taken to an external disk.

### Nightly automatic backup and external disk detection

An earlier proposed form: an automatic backup to the local disk every night, copy
it to the external disk if one is attached, a "last external backup N days ago"
indicator in the panel.

Simplified. An automatic mechanism brings more code and more silent failure paths
than the manual work; a reminder is enough.

### No backup at all

A single disk, a single copy. When any one of the five scenarios in the Context
section occurs, there is no recovery path.

### Continuous archiving (PostgreSQL WAL archiving)

Enables returning to any point in time (point-in-time recovery). In an office
environment, the setup and operating burden exceeds what it protects; also, the
archive files still have to be copied somewhere.

### File system snapshot

Shadow copy service (VSS) on Windows. To take a consistent copy of the PostgreSQL
data directory, the database must not be writing at that moment; `pg_dump`
already solves this problem with transaction consistency.

## Consequences

**Upside**

- The backup file is encrypted; if it is lost or falls into the wrong hands, its
  content cannot be read.
- The reminder is in the panel; if the user forgets, the system tells them.
- A corrupt file is noticed the moment it is produced.
- Little code, few silent failure paths.

**Cost**

- Taking a backup depends on the user. If they ignore the reminder, there is no
  backup and the system cannot force it.
- If the external disk stays attached all the time, ransomware encrypts it too; a
  disk in the same room does not survive a fire either. This is not a problem the
  software can solve.
- The encryption key (`SIFRELEME_ANAHTARI`) does not go into the backup. If it is
  lost, the backup cannot be opened. Keeping the key stored separately is the
  user's responsibility.
- The integrity check says the file can be read, not that the data is correct. No
  real restore attempt is made.

**Left to the code**

- How many days the reminder threshold will be (7 days default) and whether the
  user can change it.
