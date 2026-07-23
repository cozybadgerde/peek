# CLAUDE.md — peek

Project notes for AI-assisted work on peek. This file is **peek-specific
only**. Role, communication, the change workflow, testing categories
(`unit`/`integration`/`e2e`), the commit-message format, and the architecture
pushback rules all live in the global `~/.claude/CLAUDE.md` and are not repeated
here. The repo's `.gitmessage` is the commit template.

## Issue tracking

The [GitHub issue tracker](https://github.com/cozybadgerde/peek/issues) is the
source of truth for planned work, bugs, and feature requests. Track new issues
there, not in a file; peek keeps no `TODO.md` backlog.

- Use the `gh` CLI (GitHub) for issue operations; it authenticates against the
  signed-in GitHub account and infers the repo from the git remote. Check
  `gh issue <verb> --help` when unsure; `gh --version` prints the build.

### Reading issues

```sh
gh issue list                   # open issues (the default state)
gh issue list -s all            # -s open|closed|all
gh issue list -l enhancement    # filter by label
gh issue view <n>               # title and body
gh issue view <n> --comments    # its comments
```

### Closing issues

GitHub auto-closes an issue when a commit or merged PR that lands on the default
branch carries a closing reference. Use the commit footer for this:

```text
- resolves: #7
```

Once that lands on the default branch, the issue closes on its own. Do not run
`gh issue close` for work resolved this way. For a non-code closure (wontfix,
duplicate), close manually with a reason and comment:

```sh
gh issue close <n> -r "not planned" -c "<reason>"
```

### Labels

On GitHub, labels are **repo-scoped** (unlike Codeberg's org-level set), so each
repo owns its own. List the current labels before tagging:

```sh
gh label list
```

Reuse the standard set where it exists: `bug`, `enhancement`, `question`,
`duplicate`, `invalid`, `good first issue`, `help wanted`, and the
project-specific `contribution welcome` and `upstream`. Create a missing one
with `gh label create "<name>"` rather than inventing near-duplicates.

### Creating an issue with `gh`

`gh issue create` takes `--label` directly; pass the body from a file or inline,
and `--template <name>` fills from a `.github/ISSUE_TEMPLATE` form:

```sh
gh issue create --title "<title>" --body-file <file> --label enhancement
gh issue comment <n> --body-file <file>       # add a comment
```

Issue templates are inherited from the org-wide defaults in
[`cozybadgerde/.github`](https://github.com/cozybadgerde/.github/tree/trunk/.github/ISSUE_TEMPLATE),
not kept in this repo. For an enhancement, mirror that template: a
`### Problem or motivation`, `### Proposed solution`, and `### Alternatives
considered` section. Footer the body with where the idea came from when it helps
traceability.

## What peek is

A cozy terminal UI for browsing a server inventory **merged from several data
sources at once** (your SSH config and a hand-maintained YAML file), with the
provenance of every field preserved. Hit Enter to connect to the selected host
via its default method. Bare `peek` launches the TUI; subcommands cover the
rest (`peek list`, `peek config …`, `peek inventory …`, `peek theme …`).

## Architecture / data flow

```text
config ──▶ source.Build ──▶ []Provider ──▶ source.Collect ──▶ inventory
                                                                  │
                                          ┌───────────────────────┤
                                          ▼                       ▼
                                       ui (TUI)             connect (methods)
```

- **`config`** loads TOML: `[[sources]]`, `[connections.*]` presets, the
  `connection_order`, and the `theme`. No file → zero-config `Default()`
  (reads `~/.ssh/config`).
- **`source`** turns each `[[sources]]` into a `Provider` (`Name`, `Priority`,
  `Fetch`). `Build` dispatches on `type`; `Collect` is best-effort — a failing
  source is skipped and its error surfaced, the rest still land.
- **`inventory`** merges `Record`s into `Server`s by `CanonicalKey` — the first
  of `id`, `host`, `ip`, `url` (identity prefers the name, never the connection
  address). Merge is exact-match only; same machine under two names needs an
  explicit `id`. Higher source `Priority` wins a field; losers are kept for the
  `also: …` provenance lines. `Server.Vars()` exposes winning fields as template
  variables, plus derived `address` (= `ip` else `host`, the connection target)
  and `name` (the display label).
- **`connect`** renders the applicable presets for a server into runnable
  `Method`s (Go `text/template`); `connection_order` first, then the rest. A preset
  applies only when its `when` field is present and the command renders
  non-empty. A terminal preset is additionally dropped when a shell-bound
  connection field (`address`/`host`/`ip`/`user`/`port`) holds a value outside the
  hostname/IP/user charset, so a tainted inventory value can't inject into
  `sh -c`; `browser` presets are exempt (no shell) and go to the OS opener.
- **`ui`** is the Bubble Tea two-pane browser; it builds lipgloss styles from a
  resolved `theme.Theme`.

## Package layout

| Path               | Responsibility                                          |
|--------------------|---------------------------------------------------------|
| `cmd/peek`         | CLI (urfave/cli v3). Parses args + formats output only. |
| `internal/config`  | TOML config load/scaffold/normalize.                    |
| `internal/source`  | `Provider` interface, `Build`, `Collect`, parsers.      |
| `internal/inventory` | Merge engine, `Server`/`Record`, provenance.          |
| `internal/connect` | Server + presets → runnable connection methods.         |
| `internal/ui`      | Bubble Tea TUI and lipgloss styling.                    |
| `internal/theme`   | Embedded color themes (UI-element → hex); pure data.    |
| `internal/version` | Build metadata (set via goreleaser ldflags).            |

## peek-specific conventions

- **Layering:** command bodies in `cmd/peek` parse args and format output;
  all real logic lives in `internal/`. CLI output goes through the
  `fprintf`/`fprintln` helpers (`cmd/peek/output.go`), not bare `fmt.Print`.
- **Adding a source type:** implement `Provider` and add a case to the
  `source.Build` switch — nothing else dispatches on type. (Ansible is the next
  planned one.)
- **Themes are pure data:** embedded `internal/theme/themes/*.toml`, each a
  UI-element → hex map. Terminal/background detection stays out of the package
  (it happens in `cmd/peek/theme_resolve.go`). `theme.List()` is the single
  source of valid names.
- **Schemas stay in sync with code:** `schema/config.schema.json` (TOML config)
  and `schema/inventory.schema.json` (YAML inventory) are hand-maintained, both
  draft 2020-12. A drift test (`internal/config/schema_integration_test.go`)
  fails if the theme enums diverge from the embedded themes. Validate with
  `task audit:schema` (config via taplo, inventory via yajsv); the bundled files
  carry the editor directive (`#:schema` / `# yaml-language-server`).
- **Static field vocabulary** (`stage`, `owner`, `role`, `location`, `note`) is
  shared with the sibling tool **peep** so host descriptions carry between them;
  see `inventory.preferredOrder`. Keep CI/Taskfile/templates aligned with peep.
- **Field aliases match peep:** the canonical connection fields are `host`
  (hostname) and `ip`; `hostname`/`ip_address` are accepted as aliases and fold
  to them in `source.canonicalField` (canonical wins on collision). There is no
  authored `name` field — identity and display both derive from `host`/`ip`/`url`.
  The ssh_config source discards the `Host` alias and keys on `HostName` (falling
  back to the alias only when no `HostName` is set).

## Build / test / lint

The **Taskfile is the single source of truth** — CI installs Task plus the
pinned tools and runs `task <target>`, so local and CI never drift. Don't run
raw `go test ./...` / `golangci-lint` in CI; call the task.

| Command              | What it does                                          |
|----------------------|-------------------------------------------------------|
| `task check`         | Full gate: fmt:check, vet, lint, sec, test, test:race |
| `task test`          | Unit + integration tests (`-short` skips integration) |
| `task lint`          | golangci-lint + gomarklint + shellcheck               |
| `task tools`         | Install all pinned dev tools (matches CI)             |
| `task audit:schema`  | Validate bundled config + inventory against their schemas |
| `task run -- <args>` | Run peek with args (e.g. `task run -- list`)          |

CI lives in `.github/workflows/` (`ci`, `release`, `security`). Default branch
is `trunk`; releases fire on `v*` tags via goreleaser.
