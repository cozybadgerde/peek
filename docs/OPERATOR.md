# Operator guide

This guide covers installing Peek (rootless for yourself, or system-wide for
every user on a host) and keeping it up to date. For configuring and using
Peek, see the [user guide](USER.md).

## Before you start

Peek is a single, self-contained binary with no runtime dependencies and no
daemon. It runs when you invoke it and exits. There is nothing to enable, no
service to manage, and no open ports.

## Prerequisites

The host needs:

- Linux or macOS on `amd64` or `arm64`.
- A POSIX shell to run the install script.
- `curl` or `wget` to download the release.

### Supported platforms

Peek ships prebuilt binaries for Linux and macOS on `amd64` and `arm64`, the
platforms it is tested on. Other Unix-likes may build from source but are not
tested or released; Windows is not supported. Support is demand-driven. If you
need a platform Peek does not ship, open an issue and say so.

## Install

### Rootless (recommended)

Install the latest release into a directory on your `PATH` that you own, no
`sudo` required:

```sh
curl -sSfL https://raw.githubusercontent.com/cozybadgerde/peek/trunk/scripts/install.sh \
  | sh -s -- -b "$HOME/.local/bin"
```

Make sure `~/.local/bin` is on your `PATH`. Confirm the install:

```sh
peek version
```

### System-wide

Install into `/usr/local/bin` for every user on the host:

```sh
curl -sSfL https://raw.githubusercontent.com/cozybadgerde/peek/trunk/scripts/install.sh \
  | sudo sh
```

The script detects the OS and architecture, resolves the latest release (or the
tag you pin), verifies the download against the release `checksums.txt`, and
installs the `peek` binary.

### Install options

The script takes flags after `-s --`, or the matching environment variables:

| Flag | Env | Description |
| --- | --- | --- |
| `-b DIR` | `PEEK_BINDIR` | Install directory (default `/usr/local/bin`) |
| `-t TAG` | `PEEK_VERSION` | Release tag to install (default: latest) |

Pin a specific version instead of taking the latest:

```sh
curl -sSfL https://raw.githubusercontent.com/cozybadgerde/peek/trunk/scripts/install.sh \
  | sh -s -- -b "$HOME/.local/bin" -t v1.0.0
```

### From source

With a [Go](https://go.dev) toolchain:

```sh
go install github.com/cozybadgerde/peek/cmd/peek@latest
```

This builds from source and installs into `$(go env GOPATH)/bin`. For a local
checkout and the full build/test workflow, see the
[developer guide](DEVELOPER.md).

## Configuration

Peek reads a single user config file; it does not layer a system-wide file, and
it never reads a config from the current directory. The resolution order is:

```text
--config FILE  ->  $XDG_CONFIG_HOME/peek/config.toml  ->  built-in default
```

With no file, Peek falls back to the built-in default (the `ssh_config` source),
so a fresh install is immediately useful. To set a host default for a shared
machine, drop a `~/.config/peek/config.toml` into the skeleton profile, or
document a `--config` path your users can opt into. See the
[user guide](USER.md#configuration) for the full field, source, connection, and
theme reference.

Validate a config before relying on it:

```sh
peek config validate --config /path/to/config.toml
```

## Maintenance

Upgrade by re-running the install script with the new version:

```sh
curl -sSfL https://raw.githubusercontent.com/cozybadgerde/peek/trunk/scripts/install.sh \
  | sh -s -- -b "$HOME/.local/bin" -t v1.1.0
```

To uninstall, remove the binary (`rm ~/.local/bin/peek`, or from
`/usr/local/bin` for a system-wide install) and, if you want, your config and
inventory under `~/.config/peek/`.

## Troubleshooting

- **`peek: command not found` after install.** The install directory is not on
  your `PATH`. Add it (for a rootless install, `export PATH="$HOME/.local/bin:$PATH"`
  in your shell startup file) or install elsewhere with `-b`.
- **`cannot write to /usr/local/bin`.** The default install directory needs
  root. Re-run with `sudo`, or install rootless with `-b "$HOME/.local/bin"`.
- **No color.** Peek prints plain when output is not a terminal (a pipe or a
  file), when `NO_COLOR` is set, or on terminals without truecolor (where theme
  colors degrade to the nearest supported color).
- **Adaptive theme stays dark.** With `theme = "adaptive"`, Peek queries the
  terminal background. Some terminals do not answer (tmux, macOS Terminal.app),
  and Peek then falls back to the dark theme. Set a concrete `theme` to avoid the
  query.
- **macOS blocks the binary.** A binary downloaded through a browser is
  quarantined by Gatekeeper. Install with the script above, which is not
  quarantined, or clear the flag with
  `xattr -d com.apple.quarantine /usr/local/bin/peek`.
- **A source is missing from the list.** A missing source file is treated as
  empty and contributes nothing; a parse error is surfaced on stderr and that
  source is skipped while the others still load. Run `peek config validate` and
  `peek source list` to check what Peek is configured to read.
