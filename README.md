# eosctl

[![CI](https://github.com/eoscloud/cli/actions/workflows/ci.yaml/badge.svg)](https://github.com/eoscloud/cli/actions/workflows/ci.yaml)
[![Release](https://img.shields.io/github/v/release/eoscloud/cli)](https://github.com/eoscloud/cli/releases/latest)
[![License](https://img.shields.io/badge/license-Apache--2.0-blue)](LICENSE)

`eosctl` is the command line interface for [eos cloud](https://eoscloud.io).

## Installation

### Homebrew (macOS)

```sh
brew install --cask eoscloud/tap/eosctl
```

### Debian and Ubuntu

```sh
sudo install -d -m 0755 /etc/apt/keyrings
curl -fsSL https://apt.eoscloud.io/eos.asc | sudo gpg --dearmor -o /etc/apt/keyrings/eoscloud.gpg
echo "deb [signed-by=/etc/apt/keyrings/eoscloud.gpg] https://apt.eoscloud.io/eosctl trixie main" \
  | sudo tee /etc/apt/sources.list.d/eosctl.list
sudo apt update && sudo apt install eosctl
```

### Container image

```sh
docker run --rm -it ghcr.io/eoscloud/eosctl:latest --help
```

### Other platforms

Every [release](https://github.com/eoscloud/cli/releases) has archives for
Linux, macOS and Windows (amd64 and arm64) and `.rpm`, `.apk` and Arch Linux
packages. `SHA256SUMS` lists their checksums, `SHA256SUMS.sig` is its
signature.

## Configuration

eosctl follows the [XDG Base Directory Specification](https://specifications.freedesktop.org/basedir-spec/latest/) on **all** platforms, including macOS and Windows: `$XDG_CONFIG_HOME` is honoured wherever eosctl runs, and a relative value is ignored as the spec requires.

| Path | Purpose |
|---|---|
| `$XDG_CONFIG_HOME/eosctl/config.yaml` | User configuration — the only file eosctl writes |
| `$XDG_CONFIG_DIRS/*/eosctl/config.yaml` | Read-only system-wide defaults |
| `$XDG_CONFIG_HOME/eosctl/tokens` | Cached tokens, when the OS keyring is unavailable |

`$XDG_CONFIG_HOME` defaults to `~/.config` and `$XDG_CONFIG_DIRS` to `/etc/xdg`.

The configuration file is resolved in this order, first match winning:

1. `$XDG_CONFIG_HOME/eosctl/config.yaml`
2. `eosctl/config.yaml` under each `$XDG_CONFIG_DIRS` entry, in order

Individual `EOS_*` environment variables override whatever the resolved file contains.

There is no per-file override. Set `XDG_CONFIG_HOME` to relocate the configuration directory, which moves both `config.yaml` and the token cache together.

Nothing is created until there is something to persist: a fresh install that only runs read-only commands writes no files at all. `eosctl login` and `eosctl logout` create the directory (`0700`) and file (`0600`) on demand, always under `$XDG_CONFIG_HOME` — a config found in a system directory is never written to.

## Authentication

eosctl supports two OAuth2 authentication flows. The device flow is used by default for interactive use. The client credentials flow is intended for non-interactive environments.

### Device flow

The device flow is the default. On the first command eosctl opens a browser and prompts you to log in. After successful authentication the token is cached locally and reused for subsequent commands.

#### Example

```sh
eosctl compute vm list
```

If no browser is available, eosctl prints a URL and a user code. Open the URL manually, enter the code, and eosctl will proceed once authentication completes.

#### Token caching

- Primary: tokens are stored in the OS keyring under the service name `eosctl-device-flow`.
- Fallback: if no keyring is available, tokens are written as a JSON file inside `EOS_TOKEN_STORE_DIR`.
- Expired tokens are refreshed automatically. If the refresh fails, the device flow is triggered again.
- To log out and clear the cached token, run `eosctl logout`.

### Client credentials flow

For non-interactive environments (CI/CD, scripts, automation) you can switch to the OAuth2 client credentials flow by setting the following environment variables:

| Variable | Required | Description |
|---|---|---|
| `EOS_CLIENT_ID` | yes | OAuth2 client ID issued for your service account |
| `EOS_CLIENT_SECRET` | yes | OAuth2 client secret |
| `EOS_BASE_DOMAIN` | no | Base domain for eos API endpoints, defaults to `eoscloud.io` |
| `EOS_TOKEN_STORE_DIR` | no | Directory for caching tokens when the OS keyring is unavailable (defaults to `$XDG_CONFIG_HOME/eosctl/tokens`) |

The client credentials flow is selected automatically when both `EOS_CLIENT_ID` is set to a non-default value and `EOS_CLIENT_SECRET` is non-empty. No browser interaction is required.

> **Deprecated:** the legacy `EOSCTL_CLIENT_ID`, `EOSCTL_CLIENT_SECRET`, `EOSCTL_TOKEN_STORE_DIR`, and `EOSCTL_SERVICE_BASE_URL` environment variables are still accepted as a temporary shim — a deprecation warning is printed to stderr on every invocation. Migrate to the `EOS_*` names above. `EOSCTL_SERVICE_BASE_URL` values matching `https://{service}.<domain>` are converted to `EOS_BASE_DOMAIN=<domain>` automatically.

> **Removed:** the `--config` flag and the `EOS_CONFIG` / `EOSCTL_CONFIG` environment variables no longer exist. Setting either variable prints a warning to stderr rather than being silently ignored. Use `XDG_CONFIG_HOME` instead.

> **Deprecated:** the pre-XDG locations `~/.eosctl/config.yaml` and `~/.eosctl/tokens` are migrated automatically on the next invocation, and a notice naming the old and new path is printed to stderr. The migration runs once; afterwards the legacy directory is removed if it is empty. If a file already exists at the new location the legacy one is left in place and ignored, with a warning.

#### Example

```sh
export EOS_CLIENT_ID="your-client-id"
export EOS_CLIENT_SECRET="your-client-secret"
eosctl compute vm list
```

#### Token caching

- Primary: tokens are stored in the OS keyring under the service name `eosctl-client-credentials-flow`.
- Fallback: if no keyring is available, tokens are written as a JSON file inside `EOS_TOKEN_STORE_DIR`.
- Expired tokens are fetched automatically using the client credentials grant — no user interaction needed.
- To clear a cached token (e.g. after rotating a secret), run `eosctl logout`.

## Compute VM console and exec

This section explains how to use the interactive console and remote command execution for virtual machines.

### compute vm console

Open an interactive serial/console session to a VM. Your local terminal is switched to raw mode, key presses are sent directly, and screen output is shown in your terminal.

#### Usage

```
eosctl compute vm console <vm-id> [flags]
```

#### Key features

- Interactive TTY session connected to the VM console
- Detach without killing the session: press Ctrl+A followed by Q
- Initial and dynamic terminal size is sent to the VM (window-resize). On Windows, resize events are not propagated.

#### Notes

- You need a TTY. When run in CI or without a terminal, behavior is undefined.
- Flags for this command come from the VM console request model. Run `eosctl compute vm console --help` to see available options for your environment.

#### Examples

- Attach to the console of a VM:
```
eosctl compute vm console 123e4567-e89b-12d3-a456-426614174000
```
- Detach from the console: press `Ctrl+A`, then `Q`.

### compute vm exec

Execute a command inside a VM. By default it runs in non-interactive mode. Use `--interactive` to start a TTY session.

#### Usage

```
eosctl compute vm exec <vm-id> [command] [flags]
```

#### Command selection

A command is required. Provide it either as a positional argument after the VM ID (e.g., `bash`, `sh`, `ls -la`) or via `--command <cmd>`.

#### Interactive vs. non-interactive

- Interactive (opt-in with `--interactive`):
  - TTY is enabled; your terminal is put into raw mode.
  - Detach without terminating the remote process: press Ctrl+A followed by Q.
  - Terminal window size is sent to the VM on start and on resize (not on Windows).
- Non-interactive (default):
  - Streams stdout/stderr without TTY.
  - Suitable for scripting and piping output.

#### Environment

The `TERM` environment variable is forwarded. If not set locally, it defaults to `xterm-256color` for better compatibility.

#### Flags

Flags for this command are derived from the VM exec request model, including `--interactive` (default false). Use `eosctl compute vm exec --help` to inspect all available flags in your version.

#### Examples

- Start an interactive bash inside the VM:
```
eosctl compute vm exec <vm-id> --interactive bash
```
- Provide the command via flag instead of positional argument:
```
eosctl compute vm exec <vm-id> --command "bash"
```
- Run a one-off command non-interactively and capture output:
```
eosctl compute vm exec <vm-id> "ls -la /"
```
- Pipe output into another tool:
```
eosctl compute vm exec <vm-id> "cat /etc/os-release" | grep ^NAME=
```
- Detach from an interactive session without stopping the remote process: press `Ctrl+A`, then `Q`.

#### Platform notes

- Linux/macOS: terminal resize is detected and forwarded to the VM for both `console` and `exec` interactive sessions.
- Windows: resize events are not forwarded; interactive sessions still work, but changing the window size will not update the remote TTY.

## Error reporting

Release builds (Homebrew, APT, release archives, container image) report
errors and a 10% sample of performance traces of eosctl to eos with Sentry,
to find and fix problems. Reports contain the error or panic, the eosctl
version and environment, the request method, host and path of API calls
(only the names of query parameters, never their values) and timings. User
information such as the signed-in user or IP address is not collected on
purpose.

To opt out, set `EOS_NO_TELEMETRY` to any value other than `0` or `false`
(for example `EOS_NO_TELEMETRY=1`), or set `DO_NOT_TRACK=1`. Nothing is then
sent. Builds from source (`go build`, `go install`) report nothing: the
reporting endpoint is only set when the releases are built.

## Development

See [CONTRIBUTING.md](CONTRIBUTING.md) for building, testing and the
commit conventions.

## Contributing

Bug reports, feature requests and pull requests are welcome, see
[CONTRIBUTING.md](CONTRIBUTING.md). Please report security issues privately as
described in [SECURITY.md](SECURITY.md).

## License

Apache License 2.0, see [LICENSE](LICENSE) and [NOTICE](NOTICE).
