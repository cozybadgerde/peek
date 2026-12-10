# Peek

[![CI](https://github.com/cozybadgerde/peek/actions/workflows/ci.yml/badge.svg?branch=trunk)](https://github.com/cozybadgerde/peek/actions/workflows/ci.yml)
[![Latest release](https://img.shields.io/github/v/release/cozybadgerde/peek?include_prereleases&label=release)](https://github.com/cozybadgerde/peek/releases)
[![Open issues](https://img.shields.io/github/issues/cozybadgerde/peek?label=issues)](https://github.com/cozybadgerde/peek/issues)
![Languages](https://img.shields.io/github/languages/count/cozybadgerde/peek)

Peek at your server inventory.

![peek logo: a squirrel beside a stocked pantry, next to the word "Peek"](docs/assets/logo/logo.png)

## Motivation

I kept describing the same servers in more than one place. My SSH config held
the connection details. A YAML file I maintained by hand held the human context:
who owns a host, what stage it is in, and why it exists. Each file was
incomplete, and copying values between them made both stale immediately.

The tools I found were the wrong size. A full inventory platform or a
config-management stack was more than I needed. I could not find a small,
read-only tool for viewing hosts and connecting to them, so I built Peek.

Peek reads every source at the same time, merges records for the same machine
into a single entry, and keeps the provenance of every field. Hit
<kbd>Enter</kbd> to connect to the selected host with its default method.

## Getting started

Install the latest release (rootless, into `~/.local/bin`) and run it:

```sh
curl -sSfL https://raw.githubusercontent.com/cozybadgerde/peek/trunk/scripts/install.sh \
  | sh -s -- -b "$HOME/.local/bin"
peek
```

With no config file, Peek works out of the box by reading `~/.ssh/config`. For a
system-wide install and other options, see the [operator guide](docs/OPERATOR.md).

## Description

Peek is a terminal UI for browsing a server inventory merged from several data
sources. It preserves the provenance of every field. Bare `peek` launches the
two-pane TUI. Subcommands cover inventory listing, config, themes, and source
management (`peek list`, `peek config …`, `peek inventory …`,
`peek source list`, `peek theme …`). Peek is read-only: it never writes back to
a source.

![Peek's two-pane TUI: a host list on the left, the selected host's merged fields and connection methods on the right](docs/assets/screenshots/peek.png)

## Features

- Read an SSH config and a hand-maintained YAML file at the same time. Peek
  merges both into one list of hosts.
- Trace each field back to the source that supplied it.
- Hit <kbd>Enter</kbd> on a host to open it with its default connection method.
  Presets cover SSH, the browser, and custom commands.
- Browse hosts on the left and view merged details and connection methods on
  the right.
- Pick a bundled color theme to match your terminal.
- Peek never writes back to a source.

## Documentation

The documentation lives in the `docs/` directory:

- [User guide](docs/USER.md): configure and use Peek
- [Operator guide](docs/OPERATOR.md): install and run Peek, rootless or
  host-wide
- [Developer guide](docs/DEVELOPER.md): build the project and add a source

## Contributing

Please read our
[contributing guidelines](https://github.com/cozybadgerde/.github/blob/trunk/.github/CONTRIBUTING.md)
and [code of conduct](https://github.com/cozybadgerde/.github/blob/trunk/.github/CODE_OF_CONDUCT.md).

## Contact

Contact the maintainers through:

- website: [cozybadger.de](https://cozybadger.de)
- LinkedIn: [@cozybadgerde](https://www.linkedin.com/company/cozybadgerde/)
- e-mail: [hello@cozybadger.de](mailto:hello@cozybadger.de)

## License

[BSD 3-Clause](LICENSE) © Daniel Schier
