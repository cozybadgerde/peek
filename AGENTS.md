# Working on peek

Project-specific guidance for AI-assisted work on peek. See the
[developer guide](docs/DEVELOPER.md) for setup, testing, and the project
workflow. The repo's `.gitmessage` is the commit template.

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

GitHub auto-closes an issue when a commit or merged pull request that lands on
the default branch carries a closing reference. Use this commit footer:

```text
- resolves: #7
```

Once it lands on the default branch, the issue closes on its own. Do not run
`gh issue close` for work resolved this way. For a non-code closure (wontfix,
duplicate), close manually with a reason and comment:

```sh
gh issue close <n> -r "not planned" -c "<reason>"
```

### Labels

On GitHub, labels are repository-scoped, unlike Codeberg's organization-level
labels. List the current labels before tagging:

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

Issue templates come from the organization defaults in
[`cozybadgerde/.github`](https://github.com/cozybadgerde/.github/tree/trunk/.github/ISSUE_TEMPLATE),
not this repository. For an enhancement, use these sections:
`### Problem or motivation`, `### Proposed solution`, and
`### Alternatives considered`. When relevant, state where the idea came from.

## What peek is

A terminal UI for browsing a server inventory merged from several data sources,
such as your SSH config and a hand-maintained YAML file. Peek preserves the
provenance of every field. Press Enter to connect to the selected host with its
default method. Bare `peek` launches the TUI. Subcommands cover listing,
configuration, inventory, and themes.

## Architecture / data flow

```text
config ──▶ source.Build ──▶ []Provider ──▶ source.Collect ──▶ inventory
                                                                  │
                                          ┌───────────────────────┤
                                          ▼                       ▼
                                       ui (TUI)             connect (methods)
```

- `config` loads TOML: `[[sources]]`, `[connections.*]` presets, the
  `connection_order`, and the `theme`. With no file, `Default()` reads
  `~/.ssh/config`.
- `source` turns each `[[sources]]` into a `Provider` (`Name`, `Priority`,
  `Fetch`). `Build` dispatches on `type`. `Collect` skips a failing source,
  surfaces its error, and merges records from the remaining sources.
- `inventory` merges `Record`s into `Server`s by `CanonicalKey`, the first
  of `id`, `host`, `ip`, and `url` that is present. Identity uses the name, not
  the connection address. Merge is exact-match only; the same machine under two
  names needs an explicit `id`. Higher source `Priority` wins a field conflict;
  losing values appear in `also: …` provenance lines. `Server.Vars()` exposes
  winning fields as template variables, plus derived `address` (the connection
  target: `ip`, or `host` if `ip` is absent) and `name` (the display label).
- `connect` renders the applicable presets for a server into runnable
  `Method`s (Go `text/template`); `connection_order` first, then the rest. A preset
  applies only when its `when` field is present and the command renders
  non-empty. Peek drops a terminal preset when a shell-bound connection field
  (`address`/`host`/`ip`/`user`/`port`) contains characters outside the
  hostname/IP/user charset. This prevents a tainted inventory value from
  injecting into `sh -c`. Browser presets are exempt because they do not use a
  shell and open through the OS.
- `ui` is the Bubble Tea two-pane browser; it builds lipgloss styles from a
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
  `source.Build` switch. Nothing else dispatches on type.
- **Themes are pure data:** embedded `internal/theme/themes/*.toml`, each a
  UI-element → hex map. Terminal/background detection stays out of the package
  (it happens in `cmd/peek/theme_resolve.go`). `theme.List()` is the single
  source of valid names.
- **Schemas stay in sync with code:** `schema/config.schema.json` (TOML config)
  and `schema/inventory.schema.json` (YAML inventory) are hand-maintained, both
  draft 2020-12. A drift test (`internal/config/schema_integration_test.go`)
  fails if the theme enums diverge from the embedded themes. Validate with
  `mise run audit:schema` (config via taplo, inventory via yajsv); the bundled files
  carry the editor directive (`#:schema` / `# yaml-language-server`).
- **Static field vocabulary** (`stage`, `owner`, `role`, `location`, `note`) is
  shared with the sibling tool **peep** so host descriptions carry between them;
  see `inventory.preferredOrder`. Keep the field vocabulary aligned with peep.
- **Field aliases match peep:** the canonical connection fields are `host`
  (hostname) and `ip`; `hostname`/`ip_address` are accepted as aliases and fold
  to them in `source.canonicalField` (canonical wins on collision). There is no
  authored `name` field. Identity and display both derive from `host`/`ip`/`url`.
  The ssh_config source discards the `Host` alias and keys on `HostName` (falling
  back to the alias only when no `HostName` is set).

## Build / test / lint

`mise.toml` defines the pinned tools and the tasks used locally and in CI.

| Command | What it does |
|---------|--------------|
| `mise install` | Install the pinned tools |
| `mise run check` | Check formatting, vet, lint, and tests |
| `mise run test` | Run unit and integration tests with shuffle and a timeout |
| `mise run test:race` | Run tests with the race detector |
| `mise run build` | Build the executable in `bin/peek` |
| `mise run check:goreleaser` | Validate the release configuration |
| `mise run audit:schema` | Validate bundled configs and inventories |
| `mise run vuln` | Run the scheduled dependency vulnerability check locally |

CI lives in `.github/workflows/` (`ci`, `release`, `security`). Default branch
is `trunk`; releases fire on `v*` tags via goreleaser.
