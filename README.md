# Peek

[![CI](https://github.com/cozybadgerde/peek/actions/workflows/ci.yml/badge.svg?branch=trunk)](https://github.com/cozybadgerde/peek/actions/workflows/ci.yml)
[![Latest release](https://img.shields.io/github/v/release/cozybadgerde/peek?include_prereleases&label=release)](https://github.com/cozybadgerde/peek/releases)
[![Open issues](https://img.shields.io/github/issues/cozybadgerde/peek?label=issues)](https://github.com/cozybadgerde/peek/issues)
![Languages](https://img.shields.io/github/languages/count/cozybadgerde/peek)

Cozy peek at your server inventory.

![peek logo: a squirrel beside a stocked pantry, next to the word "Peek"](docs/assets/logo/logo.png)

## Motivation

I kept describing the same servers in more than one place. My SSH config held
the connection details. A YAML file I maintained by hand held the human
context: who owns a host, what stage it is in, why it exists. Neither side knew
the whole picture, and copying between them went stale immediately.

The tools I found were the wrong size. A full inventory platform or a
config-management stack was far too much for this. A small, read-only "let me
see my hosts and connect" tool did not exist. So I built Peek.

Peek reads every source **at the same time**, merges anything that describes the
same machine into a single entry, and keeps the provenance of every field so you
can always see who told it what. Hit <kbd>Enter</kbd> to connect to the selected
host with its default method.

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

Peek is a cozy terminal UI for browsing a server inventory merged from several
data sources, with the provenance of every field preserved. Bare `peek` launches
the two-pane TUI; subcommands cover the rest (`peek list`, `peek config …`,
`peek inventory …`, `peek source list`, `peek theme …`). It is read-only: Peek
never writes back to a source.

![Peek's two-pane TUI: a host list on the left, the selected host's merged fields and connection methods on the right](docs/assets/screenshots/peek.png)

## Features

- **One inventory, many sources.** Read your SSH config and a hand-maintained
  YAML file at the same time, merged into a single list of hosts.
- **Provenance kept.** Every field remembers who told it what, so you can
  always trace a value back to its source.
- **Connect from the couch.** Hit <kbd>Enter</kbd> on a host to open it with
  its default method. Presets cover SSH, the browser, and whatever else you
  wire up.
- **Cozy two-pane TUI.** Browse hosts on the left, read the selected host's
  merged details and connection methods on the right.
- **Themeable.** Pick a bundled color theme to match your terminal.
- **Read-only and calm.** Peek never writes back to a source.

## Documentation

The documentation lives in the `docs/` directory:

- [User guide](docs/USER.md): configure and use Peek
- [Operator guide](docs/OPERATOR.md): install and run Peek, rootless or
  host-wide
- [Developer guide](docs/DEVELOPER.md): build the project and add a source

## Contributing

First off, thank you for considering contributing to this project. This document
assumes that you read it to understand how to contribute, raise issues, and
submit pull requests.

Please read our
[contributing guidelines](https://github.com/cozybadgerde/.github/blob/trunk/.github/CONTRIBUTING.md)
and [code of conduct](https://github.com/cozybadgerde/.github/blob/trunk/.github/CODE_OF_CONDUCT.md)
for more information.

## Contact

In case of any questions or feedback, please contact the project maintainers or
network with us via:

- website: [cozybadger.de](https://cozybadger.de)
- LinkedIn: [@cozybadgerde](https://www.linkedin.com/company/cozybadgerde/)
- e-mail: [hello@cozybadger.de](mailto:hello@cozybadger.de)

## License

[BSD 3-Clause](LICENSE) © Daniel Schier
