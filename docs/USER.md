# User guide

This guide covers configuring and using Peek. Peek browses a server inventory
merged from several data sources at once and connects you to the selected host.

## Before you start

To install Peek, see [getting started](../README.md#getting-started) in the
README for a quick rootless install, or the [operator guide](OPERATOR.md) to set
it up system-wide.

With no config file, Peek works out of the box by reading your `~/.ssh/config`.

## Usage

Bare `peek` launches the TUI. Everything else is a subcommand:

```sh
peek                         # launch the two-pane TUI
peek list                    # print the merged inventory as text and exit
peek --config ./peek.toml    # use a specific config file
```

Commands:

| Command | Description |
| --- | --- |
| `peek` | Launch the TUI (default) |
| `peek list` | Shortcut for `peek hosts list` |
| `peek hosts list` | Print all hosts, merged from every source, with provenance |
| `peek config path` | Print the resolved config file path |
| `peek config show` | Print the effective config (after defaults) as TOML |
| `peek config init [-f]` | Write a commented starter config |
| `peek config edit` | Open the config in `$EDITOR` (scaffolds one if missing) |
| `peek config validate` | Check the config for problems, without contacting any source |
| `peek inventory init [-f]` | Write a commented starter YAML inventory |
| `peek inventory edit` | Open the inventory in `$EDITOR` (scaffolds one if missing) |
| `peek inventory list` | Print the hosts you declared, parsed |
| `peek inventory show` | Print the raw inventory file |
| `peek inventory validate` | Parse the inventory and report problems |
| `peek source list` | Print the configured sources, in declared order |
| `peek theme list` | List available themes (the active one marked) |
| `peek theme show [name]` | Preview a theme's colors (defaults to the active one) |
| `peek version` | Print version (also: `peek --version`) |
| `peek about` | Print license and contact information |
| `peek completion <bash\|zsh\|fish>` | Emit a shell completion script |

Global flag:

| Flag | Description |
| --- | --- |
| `--config <path>` | Use this config file, bypassing discovery |

`config init`/`edit` and `inventory init`/`edit` take `--force` (`-f`) to
overwrite an existing file. `inventory` subcommands also take `--path <file>` to
act on a specific inventory, overriding the configured `yaml` source.

## The TUI

`peek` opens a two-pane browser: a host list on the left, the selected host's
detail on the right. The detail pane shows each field's winning value, a muted
`also: …` line for any conflicting value from a lower-priority source, the
contributing sources, and the connection methods that apply. <kbd>Enter</kbd>
runs the first (default) method; <kbd>c</kbd> opens the full menu.

| Key | Action |
| --- | --- |
| <kbd>↑</kbd>/<kbd>↓</kbd>, <kbd>k</kbd>/<kbd>j</kbd> | Move the selection |
| <kbd>PgUp</kbd>/<kbd>PgDn</kbd>, <kbd>Ctrl-B</kbd>/<kbd>Ctrl-F</kbd> | Move a page; <kbd>Ctrl-U</kbd>/<kbd>Ctrl-D</kbd> move a half page |
| <kbd>g</kbd>/<kbd>Home</kbd>, <kbd>G</kbd>/<kbd>End</kbd> | Jump to top / bottom |
| <kbd>/</kbd> | Filter by name or any field; <kbd>Esc</kbd> clears it |
| <kbd>Enter</kbd> | Connect with the default method |
| <kbd>c</kbd> | Choose a connection method (<kbd>←</kbd>/<kbd>→</kbd> to pick) |
| <kbd>r</kbd> | Re-fetch every source |
| <kbd>q</kbd>, <kbd>Ctrl-C</kbd> | Quit |

The filter matches the display name and every field value, so `/prod` finds
every host with `stage = prod`.

## Configuration

Peek reads a single TOML file, resolved in this order:

```text
--config FILE  ->  $XDG_CONFIG_HOME/peek/config.toml  ->  built-in default
```

`$XDG_CONFIG_HOME` defaults to `~/.config`, so the conventional path is
`~/.config/peek/config.toml`. Run `peek config path` to print the path Peek
resolves, and `peek config show` to print the effective config (your file merged
over the defaults) as TOML.

Two behaviors worth knowing:

- **No config file** → Peek uses the built-in default, which enables the
  `ssh_config` source reading `~/.ssh/config`. This is why Peek is useful with no
  setup.
- **A config file with no `[[sources]]`** → Peek reads exactly the sources you
  declare. An empty source set means no hosts, by design: the default
  `ssh_config` source is only implied when there is no file at all.

Write a commented starter to edit:

```sh
peek config init                 # write ~/.config/peek/config.toml
peek config init --force         # overwrite an existing one
peek config edit                 # open it in $EDITOR (scaffolds if missing)
```

Paths in the config may use `~` for your home directory and `${ENV}` references.

### Sources

Each `[[sources]]` block is one place Peek discovers hosts. Every source has a
`type`, a `name` (defaults to the type), a `priority` (higher wins a field
conflict), and a `path`.

| Type | Reads |
| --- | --- |
| `ssh_config` | An OpenSSH client config (e.g. `~/.ssh/config`) |
| `yaml` | A hand-maintained YAML list of servers |

```toml
[[sources]]
type = "ssh_config"
name = "ssh"
priority = 10
path = "~/.ssh/config"

[[sources]]
type = "yaml"
name = "inventory"
priority = 20
path = "~/.config/peek/servers.yaml"
```

All sources are fetched and merged into the list as each one returns. A source
that fails (a missing file is fine and contributes nothing; a parse error is
not) is skipped and its error surfaced, while the others still land.

**`ssh_config`** turns each concrete `Host` block into a host. It keys on
`HostName` (the `Host` alias is a local nickname and is discarded, so aliases
sharing one `HostName` collapse into a single host); when a block has no
`HostName`, the alias is the fallback. `User`, `Port` (unless the default 22),
and `IdentityFile` carry over. Wildcard patterns (`Host *.example.com`) configure
a group, not a host, and are skipped.

**`yaml`** reads either a top-level `servers:` list or a bare list of mappings.
Each mapping is one host. The canonical connection fields are `host` (hostname)
and `ip`; `hostname` and `ip_address` are accepted as aliases and fold to them.
Any other key becomes a displayed field. An optional `[sources.map]` projects a
foreign schema onto Peek's fields, so only mapped keys survive:

```toml
[[sources]]
type = "yaml"
name = "cmdb"
priority = 20
path = "~/cmdb.yaml"
[sources.map]
host = "fqdn"       # peek field = source key
ip   = "address"
id   = "asset_tag"  # the special target "id" sets an explicit identity
```

### Host fields

Peek has no fixed schema beyond the connection and identity fields; any key in
your YAML becomes a field shown in the detail pane. These names are recognized
and sorted to the top, in this order:

| Field | Meaning |
| --- | --- |
| `host` | Hostname (fqdn or short); a connection field and identity |
| `ip` | IP address; a connection field and identity |
| `user` | Login user |
| `port` | SSH port |
| `stage` | Deployment stage (e.g. `prod`) |
| `owner` | Owning person or team |
| `role` | Machine role (e.g. `web`, `db`) |
| `location` | Datacenter, region, or rack |
| `note` | Free-form annotation |
| `os` | Operating system |
| `tags` | List of tags |

The descriptive block (`stage` … `note`) is the static vocabulary shared with
the sibling tool [peep](https://github.com/cozybadgerde/peep), so a host
description carries between them. Other identity keys are `id` (an explicit
identity, see below) and `url` (used by browser presets, and as identity for a
host that has only a URL).

### How merging works

Every source returns records about hosts. Records collapse by **identity**, the
first of these that is present:

```text
id  ->  host  ->  ip  ->  url
```

Identity prefers the *name*, never the connection address, so a host known as
`web01.example.com` in one source and by the same hostname in another becomes one
entry. The connection *target* is derived separately as `address` (the `ip` if
set, otherwise the `host`).

A host seen in several sources becomes one entry whose fields are the **union**
of what each source knew. When two sources set the *same* field to *different*
values, the higher-`priority` source wins; a tie is broken by source name. The
losing value is not thrown away; it shows as a muted `also: …` line so you can
always see where a value came from.

Merging is **exact-match only**: the same machine under two different names (a
short name in one source, an fqdn in another) does **not** merge automatically.
To bridge them, give both records the same explicit `id`:

```yaml
- id: gw-prod
  host: gateway.example.com
  ip: 10.0.40.1
- id: gw-prod
  host: gw
  user: netops
```

### Connections

A connection is a Go [`text/template`](https://pkg.go.dev/text/template) command
rendered with the selected host's fields. Peek ships `ssh` and `web` presets;
add your own under `[connections.<name>]`. A preset applies only when the field
named in its `when` is present on the host and the command renders to non-empty
text. `connection_order` lists presets in priority order: the first applicable
one fires on <kbd>Enter</kbd>, and the rest (followed by any unlisted presets,
alphabetically) fill the <kbd>c</kbd> menu. Omit `connection_order` and Peek
falls back to alphabetical order, so set it explicitly to control which preset
is the <kbd>Enter</kbd> default. `browser = true` opens the rendered command (a
URL) with your OS default opener instead of running it in the terminal.

```toml
connection_order = ["ssh", "web"]

[connections.ssh]
command = "ssh {{if .user}}{{.user}}@{{end}}{{.address}}{{if .port}} -p {{.port}}{{end}}"
when = "address"

[connections.web]
command = "{{.url}}"
when = "url"
browser = true

# mosh is a drop-in ssh alternative; a browser preset opens a dashboard URL.
[connections.mosh]
command = "mosh {{if .user}}{{.user}}@{{end}}{{.address}}"
when = "address"

[connections.grafana]
command = "https://grafana.example.com/d/host/{{.name}}"
when = "name"
browser = true
```

Template variables are the host's fields plus a few derived ones:

| Variable | Value |
| --- | --- |
| `{{.host}}` | Hostname |
| `{{.ip}}` | IP address |
| `{{.address}}` | Connection target: `ip` if set, else `host` |
| `{{.user}}`, `{{.port}}`, `{{.url}}` | The matching fields, when present |
| `{{.name}}` | Display label |
| `{{.<field>}}` | Any other inventory field (e.g. `{{.role}}`) |

A missing variable renders empty, so guard optional parts with `{{if .user}}…
{{end}}` as the `ssh` preset does.

**Security: trust your sources.** A connection runs through your shell, with the
host's field values substituted into the command. Those values come from your
sources: your `~/.ssh/config` and any `yaml` inventory you point Peek at. Peek
does not sandbox or escape them, so a field value containing shell metacharacters
(`;`, `|`, `` ` ``, `$(…)`, …) would be *executed*, not treated as data, the
moment you connect to that host. Treat an inventory the way you would treat a
shell script: only use files you control or trust. This matters most for an
inventory you did not author yourself, such as a shared or generated one.

As a safety net, Peek will not offer a *terminal* connection when a connection
field (`host`, `ip`, `address`, `user`, or `port`) contains characters outside
the normal hostname/IP/username set, so for such a host the method simply will
not appear. Browser presets are unaffected.

### Themes

The TUI's colors come from a named theme, set with `theme = "…"`:

```toml
theme = "catppuccin-mocha"
```

Available themes: `catppuccin-latte`, `catppuccin-frappe`,
`catppuccin-macchiato`, `catppuccin-mocha` (the default), and `dracula`. List
them with `peek theme list` (the active one is marked) and preview a theme's
colors with `peek theme show <name>`.

To follow the terminal's light/dark background, set `theme = "adaptive"` and name
the two themes to switch between:

```toml
theme       = "adaptive"
theme_dark  = "catppuccin-mocha"
theme_light = "catppuccin-latte"
```

Background detection runs only in `adaptive` mode and only on a color-capable
terminal; a concrete theme never queries the terminal. When the terminal does
not report its background (e.g. under tmux, or macOS Terminal.app), Peek falls
back to the dark theme. There is no `none` theme; color degrades on its own when
output is not a terminal, when `NO_COLOR` is set, or on terminals without
truecolor.

## Validation

Two commands check your files without connecting to anything, so a mistake
surfaces before it reaches the TUI:

```sh
peek config validate                 # check the resolved config
peek inventory validate              # parse the inventory and count hosts
```

`config validate` confirms the file parses, has no unknown keys, names a valid
theme, gives every `[[sources]]` a known `type`, compiles every connection
command template, and only lists `connection_order` presets that are defined. It
prints every problem at once and exits non-zero if any are found; a missing file
is reported as "using built-in defaults", which is valid by construction.

## The authored inventory

The `yaml` source reads a file you maintain. The `inventory` subcommands act on
it directly, scaffolding, editing, and parsing it without merging:

```sh
peek inventory init                  # write ~/.config/peek/servers.yaml
peek inventory edit                  # open it in $EDITOR (scaffolds if missing)
peek inventory list                  # the parsed hosts (no merge, no provenance)
peek inventory show                  # the raw file
peek inventory validate              # parse and report problems
```

By default these act on the file of your configured `yaml` source, or the
conventional `~/.config/peek/servers.yaml` if none is configured. Pass
`--path <file>` to act on a specific file. After `inventory init`, Peek reminds
you to add the file as a `[[sources]]` block if it is not configured yet.

## Scripting

`peek list` prints the merged inventory as plain text and exits, handy in
scripts and for confirming a config produces the hosts you expect:

```sh
peek list                            # the merged inventory, as text
peek --config ./peek.toml list       # against a specific config
peek source list                     # the configured inputs, before any fetch
peek config show                     # the effective config, as TOML
```

## Shell completion

Peek ships completion for bash, zsh, and fish. `peek completion <shell>` prints
the script; source it from your shell's startup file, or install it where your
shell looks for completions:

```sh
# bash, in ~/.bashrc
source <(peek completion bash)

# zsh, in ~/.zshrc
source <(peek completion zsh)

# fish
peek completion fish > ~/.config/fish/completions/peek.fish
```
