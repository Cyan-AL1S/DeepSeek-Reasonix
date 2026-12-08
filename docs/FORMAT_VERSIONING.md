---
owner: @esengine
backup: @SivanCola
status: draft
reviewed: 2026-12-08
---

# Format versioning and the 2.x freeze

Status: draft evidence for ROADMAP G3. Reviewed 2026-12-08 against `cd20bb5`.

G3 asks that session and config formats carry a version and a migration path,
and are frozen for the 2.x line. This page lists what exists, what is missing,
and what a freeze would have to mean.

## Current versions

| Format | Version field | Current | Reader behaviour | Migration entry |
| --- | --- | --- | --- | --- |
| User config `config.toml` | `config_version` | `freshConfigVersion = 12` on a file this build writes from nothing; `lastUpgradeConfigVersion = 6` | Old files are upgraded in place on startup; unknown sections are preserved | `ApplyUserConfigUpgradesOnStartup` → `applyVersionedUpgrades` (`internal/contract/config/pricing.go`) |
| Session event log | event schema | writes `sessionEventSchemaVersion = 1`; reads up to `sessionEventImageBlobsSchemaVersion = 3` | Refuses a log newer than it supports instead of misreading it | `internal/state/sessionstore/session_content.go`, `session_dag_read.go` |
| Session DAG view | `schema_version` | `sessionDAGSchemaVersion = 2` | Rejects any other version | `session_dag_read.go` |
| Session display index | `schema_version` | `SessionDisplayIndexSchemaVersion = 1` | Rejects any other version | `session_display_index.go` |
| Branch metadata | `schema_version` | `BranchMetaCountsVersion = 2` | Version 1 is the initial shape | `internal/state/sessionstore/branch.go` |
| Compaction state | `schema_version` | `CompactionStateSchemaCurrent` (v3) | Older versions upgrade; unknown versions are refused | `internal/state/sessionstore/compaction_state.go` |
| Composition archive | `version` | `NativeArchiveVersion = 2`, live `NativeArchiveLiveVersion = 3` | Format version is compared against the live binding | `composition_archive.go` |
| Composition events | event schema | `sessionEventCompositionSchemaVersion = 4`, live `5` | Schema 4 and 5 both decode | `composition_events.go` |
| Usage report | `version` | `usagereport.Version = 1` | Readers accept older versions | `internal/state/usagereport/usagereport.go` |

Two version numbers coexist on purpose. `freshConfigVersion = 12` is what this
build writes so a 1.x build, whose own latest upgrade is 12, does not treat the
file as old and rewrite it whole. `lastUpgradeConfigVersion = 6` is the newest
upgrade this build applies to an existing file.

## What the freeze should mean

- **Additive only.** New fields are optional and ignored by older readers; an
  existing field never changes meaning within the frozen line.
- **Semantic change = new schema.** A changed meaning bumps the schema and the
  reader keeps decoding the old one; refusing is preferable to guessing.
- **No silent downgrade.** A reader that meets a newer schema says so; it does
  not read the subset it recognises and report success.
- **Shared files are not ours alone.** `config.toml` and `sessions/` are shared
  with 1.x. A freeze here constrains what 2.x writes, not what 1.x may do.

## Gaps

1. There is no single registry. This page is the first attempt; it must be kept
   in step with the constants above or it becomes another table that drifts.
2. The session DAG view and the display index accept only the current version.
   They are derived state and can be rebuilt, so the honest answer today is
   "delete and rebuild", not "migrate" — that should be stated, or a rebuild
   path should be implemented.
3. The usage report accepts older versions but has no documented upgrade rule.
4. No test asserts that a schema bump keeps the previous reader. The per-format
   tests cover their own current version only.

## Decision needed

- Which formats the freeze covers (all of the table, or only the shared ones).
- The version at which the freeze starts, and whether `format_version` is added
  to the session log header.
- Who signs off, and where the freeze is announced, since G3 is a GA gate.
