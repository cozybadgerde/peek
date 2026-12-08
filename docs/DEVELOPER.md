# Developer guide

This guide covers setting up Peek for development and extending it, most
commonly by adding a new source type. For installing and using the binary, see the
[user guide](USER.md).

## Before you start

Before you start, please read our
[contributing guidelines](https://github.com/cozybadgerde/.github/blob/trunk/.github/CONTRIBUTING.md)
and our
[code of conduct](https://github.com/cozybadgerde/.github/blob/trunk/.github/CODE_OF_CONDUCT.md).

## Prerequisites

- [Git](https://git-scm.com/)
- [mise](https://mise.jdx.dev/getting-started.html), which installs the pinned
  Go version and development tools listed in `mise.toml`

## Getting the code

```sh
git clone https://github.com/cozybadgerde/peek.git
cd peek
mise install
mise run check
```

If mise asks you to trust `mise.toml`, review it first. Installing tools requires
network access. Go commands download module dependencies as needed.

## Project layout

```text
cmd/peek/            CLI (urfave/cli v3): parses args + formats output only
internal/
  config/            TOML config load / scaffold / normalize / validate
    builtin/         embedded default.toml (go:embed)
  source/            Provider interface, Build, Collect, parsers
  inventory/         merge engine, Server/Record, provenance
  connect/           server + presets -> runnable connection methods
  ui/                Bubble Tea TUI and lipgloss styling
  theme/             embedded color themes (UI element -> hex); pure data
    themes/          embedded *.toml theme files (go:embed)
  version/           build metadata (set via goreleaser ldflags)
schema/              hand-maintained JSON Schemas for config + inventory
scripts/             POSIX install.sh
tests/fixtures/      shared ssh_config + yaml + config fixtures
```

The data flows in one direction:

```text
config -> source.Build -> []Provider -> source.Collect -> inventory
                                                              |
                                          +-------------------+
                                          v                   v
                                       ui (TUI)         connect (methods)
```

Peek is built on [Bubble Tea](https://github.com/charmbracelet/bubbletea) and
[Lip Gloss](https://github.com/charmbracelet/lipgloss) for the TUI,
[urfave/cli](https://github.com/urfave/cli) for the command line,
[BurntSushi/toml](https://github.com/BurntSushi/toml) and
[yaml.v3](https://pkg.go.dev/gopkg.in/yaml.v3) for parsing, and
[kevinburke/ssh_config](https://github.com/kevinburke/ssh_config) for the SSH
config source.

### Layering

Command bodies in `cmd/peek` parse arguments and format output; all real logic
lives in `internal/`. CLI output goes through the `fprintf`/`fprintln` helpers in
`cmd/peek/output.go`, not bare `fmt.Print`.

## Adding a source

A source type is a `Provider` plus one switch case. The `Provider` interface
(`internal/source/source.go`) is deliberately tiny:

```go
type Provider interface {
    Name() string
    Priority() int
    Fetch(ctx context.Context) ([]inventory.Record, error)
}
```

1. Implement the interface in a new `internal/source/<type>.go`. Embed the shared
   `base` for `Name`/`Priority`, and have `Fetch` return one `inventory.Record`
   per host. Use `mapRecord` to fold raw keys onto Peek's canonical fields and
   apply the optional `[sources.map]`; refer to those field names via the
   `inventory.Field*` constants rather than string literals. A missing local file
   should return `nil, nil` (it contributes nothing), not an error.
2. Add a `typeXxx` constant in `source.go`, then reference it from both a new
   `case` in the `Build` switch and `KnownTypes()` right above it; sharing the
   constant keeps the two from drifting. `Build` is the only place that dispatches
   on type; `KnownTypes` is the vocabulary used by `config validate` and help text.
3. Add the type (and any new fields it introduces) to
   `schema/inventory.schema.json` if it reads a file format, and document it in
   [docs/USER.md](USER.md#sources).

`Collect` fetches every provider concurrently and merges the results,
best-effort: a provider whose `Fetch` fails is skipped with its error surfaced,
while the rest still land. You get that for free by implementing `Provider`. If
your `Fetch` can block (a network call), honor the passed `ctx` so a caller can
bound it with a deadline.

Records merge by identity (`id` > `host` > `ip` > `url`) in `internal/inventory`;
a higher source `Priority` wins a field conflict and the loser is kept for the
`also: …` provenance line. Nothing about merging is per-source, so a new source
needs no merge changes.

## Adding a theme

Themes are pure data. Drop an `internal/theme/themes/<name>.toml` file: a flat
`ui-element = "#hex"` map, with the filename as the theme name. It is embedded
via `go:embed` and registered at startup, so no Go change is needed.
`theme.List()` is the single source of valid names. Terminal and background
detection stays out of the package; it happens in `cmd/peek/theme_resolve.go`.

Add the new theme name to the `theme` enums in `schema/config.schema.json`. A
drift test (`internal/config/schema_integration_test.go`) fails the build if the
schema's theme enum diverges from the embedded themes, so a forgotten entry
cannot ship.

## Schemas

Two hand-maintained JSON Schemas (both draft 2020-12) document the file formats:

- `schema/config.schema.json` for the TOML config
- `schema/inventory.schema.json` for the YAML inventory

They are an editor and audit artifact, not a runtime check; Peek validates
config natively in Go (`config.Validate`), and the schemas drive editor
completion via the `#:schema` / `# yaml-language-server` directives the bundled
files carry. Validate the bundled files against them with `mise run audit:schema`
(config via taplo, inventory via yajsv). When you change a theme, source type, or
field, update the matching schema; the drift test keeps the theme enums honest,
but the rest is on you.

## Useful commands

The `mise.toml` file defines the tools and tasks used locally and in CI. Use
`mise tasks ls` to list them. Checks do not edit files.

```sh
mise run check             # formatting, vet, lint, and tests
mise run test:race         # tests under the race detector
mise run build             # build the executable in bin/peek
mise run check:goreleaser  # validate the release configuration
mise run fmt               # format Go source
mise run audit:schema      # validate bundled config and inventory
mise run vuln              # govulncheck, also run weekly in CI
go run ./cmd/peek list     # run peek from source
```

The Go linter includes gosec. CI also runs race tests, a build, and the
GoReleaser configuration check. The schema audit is a separate local check.

### Tests

Tests follow three categories: `unit` (one function, no I/O), `integration`
(crosses a real boundary: filesystem, another module), and `e2e` (a full flow
through the running system). Integration tests are gated behind `testing.Short()`,
so `go test -short ./...` runs only the unit suite while `mise run test` runs
both. The mise test tasks disable cached results, shuffle test order, and set a
120-second timeout per package. A failing shuffled run prints its seed.
The widest integration check of the pipeline is
`cmd/peek/list_integration_test.go`: it runs `peek list` over the
shared fixtures in `tests/fixtures/` and compares the rendered output to
`cmd/peek/testdata/list.golden`. After an intentional output change, regenerate
the golden file with:

```sh
go test ./cmd/peek -run List -update
```

The fixtures double as a manual-review aid; from the repo root,
`go run ./cmd/peek --config tests/fixtures/config.toml list` prints the same
merged inventory the golden test pins.

## Compatibility and versioning

From 1.0 on, Peek follows [semantic versioning](https://semver.org). The stable
public surface is:

- the config schema: top-level keys and the `[[sources]]` / `[connections.*]`
  table keys, captured in `schema/config.schema.json`;
- the inventory schema: the YAML file shapes and host fields, captured in
  `schema/inventory.schema.json`;
- source `type` names and the connection-template variables;
- theme names;
- CLI subcommands and flags, and the plain-text output of `peek list`.

A change is **breaking** (major bump) if it removes or renames a config key,
source type, template variable, or theme, drops or renames a CLI subcommand or
flag, or changes the `peek list` output format. A change is **additive** (minor
bump) if it adds any of those without altering existing behavior. Bug fixes that
do not change the surface are patches.

## Releasing

Releases are cut by GoReleaser on a version tag, via
`.github/workflows/release.yml`. To publish `vX.Y.Z`:

```sh
mise exec -- goreleaser release --snapshot --clean  # optional local dry-run
git tag v1.0.0             # v-prefixed semver, required by the Go module system
git push origin v1.0.0     # the tag push triggers the release workflow
```

Prereleases use a semver suffix: `v1.0.0-alpha.0`, `v1.0.0-rc.1`. CI lives in
`.github/workflows/` (`ci`, `release`, `security`); the default branch is
`trunk`.
