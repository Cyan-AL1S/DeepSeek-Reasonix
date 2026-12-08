# Skill packs

Third-party Agent Skills kept here so a fork does not have to re-download them.
They are **not** loaded from this directory: copy the pack you want into a
Reasonix home or a project.

```sh
# user-global
cp -r skills/superpowers/* ~/.reasonix/skills/
cp -r skills/stitch/plugins/*/skills/* ~/.reasonix/skills/

# or per project
cp -r skills/superpowers/* .reasonix/skills/
```

| Pack | Source | License | Notes |
| --- | --- | --- | --- |
| `superpowers/` | [obra/superpowers](https://github.com/obra/superpowers) | MIT | 15 skills covering brainstorming, TDD, planning, worktrees, review and verification. Includes the pack's own scripts and references. |
| `stitch/` | [google-labs-code/stitch-skills](https://github.com/google-labs-code/stitch-skills) | Apache-2.0 | 16 skills across `stitch-build`, `stitch-design`, `stitch-utilities`. Requires a Stitch MCP server to be configured; the skills describe the calls, they do not bundle it. |

Each pack keeps its upstream `LICENSE`. Text is copied verbatim; adapt a skill
in the Reasonix home rather than editing the vendored copy, so a refresh stays
possible.
