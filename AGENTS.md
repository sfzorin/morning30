# AGENTS.md

<!-- BEGIN DANNIE-GIT-IDENTITY -->
# Git Identity

When committing in this workspace, use:

```bash
git config user.name "sfzorin"
git config user.email "s.zorin@dannie.cc"
```

Commits should appear as `sfzorin <s.zorin@dannie.cc>`.
<!-- END DANNIE-GIT-IDENTITY -->

## GitHub authentication

The GitHub destination for this checkout is `sfzorin/morning30`. Verify the remote before a remote write. Use the configured credential helper and the approved account; never put tokens in remotes, commands, logs or documentation.

On this workstation, the default for `dnn-cc/*` and `sfzorin/*` is the `gh` macOS keychain account `sfzorin`. If `GH_TOKEN` is set, unset it for the command so the configured keychain profile wins. Do not source `.github-tokens.env` or search for historical PATs. For `3pcb-ru/*`, use only the profile supplied by the owner; never substitute a Dannie token. Verify the authenticated identity and repository access without printing credentials. If the required profile is unavailable, report the exact access blocker and continue independent local work. Authentication does not authorize a commit, push or deployment.

# Project Notes

This project is deployed to `morning30.com` from:

```text
https://github.com/sfzorin/morning30
```

Do not commit local databases, deploy keys, secrets, or generated runtime state:

```text
morning.db
morning.db-*
.codex-ssh
.env
.env.*
```
