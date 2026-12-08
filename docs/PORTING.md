---
owner: @esengine
backup: @SivanCola
status: draft
reviewed: 2026-12-08
---

# 1.x → 2.x porting list (ROADMAP W3)

Status: first pass, 2026-12-08. W3 is "not started" in the roadmap; this page is
the structure plus the items the tree already answers to.

## What this list is for

W3 asks that every 1.x fix, test and behaviour be marked as **ported**,
**reimplemented** or **not carried over**. It is a decision record, not a task
list: a row is closed by a decision, not by code volume.

## Already answered by the tree

| Area | 1.x behaviour | 2.x state | Where it is recorded |
| --- | --- | --- | --- |
| Sessions written by 1.x (schema 1, 2, `sessions-v4`) | Open and continue in 1.x | Reimplemented: 2.x reads all three, imports `sessions-v4` on first open, never writes a 1.x file | `docs/MIGRATING.md` (S1–S6), `internal/state/migration` |
| Shared user home (`config.toml`, `.env`, commands, skills, hooks, memory) | Read and written by 1.x | Reimplemented on the same files; unknown sections are preserved | `docs/MIGRATING.md` |
| Permission modes (`workspace-write`, `danger-full-access`, `read-only`, `yolo`) | Named modes | Reimplemented with 2.x names and semantics | `docs/MIGRATING.md` (Commands) |
| `reasonix run/serve/web/acp/mcp/setup/doctor` | Present | Ported under the same names | `docs/MIGRATING.md` |
| `reasonix bot` | Present | Not carried over; the `[bot]` config section stays for 1.x | `docs/MIGRATING.md` |
| VS Code extension | Launches the CLI on `PATH` | Ported as an ACP client of `reasonix acp` | `README.zh-CN.md` (editor section) |
| Trust prompt for a folder | Absent | New in 2.x, kept | `docs/MIGRATING.md` (Trusting a folder) |

## Known gaps inside 2.x (from `docs/STUDIO_PARITY.md`)

These are 1.x desktop capabilities still **Missing** in Studio. They are not W3
rows by themselves, but a row closed as "not carried over" needs one of these to
be decided rather than left missing.

| Capability | Tracking |
| --- | --- |
| AI rename of a session | #11570 |
| Project-name context menu | #12089, #12324 (open PR) |
| "Add to chat" bar on selected transcript text | #11954 |
| Model picker with vendor icons, search and favourites | #12354, #11403 |
| Mermaid diagrams in Markdown | No issue yet; no `mermaid` dependency in the Studio frontend |
| Completion sound | #11876 |
| Soft Aurora colour style | #11680; the kernel still accepts `theme_style="aurora"` |

## What still has to be enumerated

The 1.x line's own change history is the missing input. To finish W3:

1. Read `main-v2`'s changelog and release notes for the window where both lines
   were maintained (`docs/ROADMAP.md` M1–M4).
2. For each fix that matters on both lines, decide **ported** / **reimplemented**
   / **not carried over**, and link the 2.x commit, test or issue.
3. A fix that is still absent and worth carrying becomes an issue on `studio`,
   not a row in this table with no owner.

Until step 1 is done this page is a skeleton; it must not be read as "W3 done".

## Maintenance

- A change that carries a 1.x fix adds or closes its row in the same PR.
- "Unverified" is not a status here: either the 2.x behaviour is cited, or the
  row is not written.
