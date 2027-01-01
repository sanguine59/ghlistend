# ghlistend

A headless GitHub notifications daemon for Linux (coming soon for Windows & Mac). Polls the GitHub
Notifications REST API and dispatches native toasts via D-Bus. No UI, no tray
icon — just a background service you wire into systemd and forget about.

> issues are tracked. See [Limitations](#limitations).

## Why

GitHub's bell icon only exists in the browser. If you live in a terminal,
notifications about mentions, review requests, and CI failures arrive
whenever you happen to refresh a tab. `ghlistend` brings them into your
desktop notification stack the same way `mail` or Slack would.

## How it works

- **Polls**, not webhooks. Webhooks need a public HTTPS endpoint, which
  doesn't work behind NAT. The Notifications REST API is designed for
  polling: `If-Modified-Since` requests return `304 Not Modified` for free
  (no rate-limit cost), and the server tells the client how often to poll
  via `X-Poll-Interval`.
- **D-Bus** for delivery. We call `org.freedesktop.Notifications.Notify`
  directly, so any notification daemon (dunst, mako, GNOME Shell, KDE) works
  out of the box. If D-Bus is temporarily unavailable (e.g. laptop wake),
  the notification is held and retried on the next poll cycle.
- **SQLite** for state. A tiny local database tracks which threads have been
  notified and the last `Last-Modified` checkpoint so we resume cleanly
  across restarts.
- **Keyring** for the token. The Personal Access Token lives in libsecret
  (via `gnome-keyring` / `kwallet` / equivalent), not a config file.

See [`ghlistend-spec.md`](./ghlistend-spec.md) for the full design notes.

## Prerequisites

Before installing, make sure you have the following:

| Requirement | Notes |
|---|---|
| **Go 1.22+** | Check with `go version`. Install from [go.dev/dl](https://go.dev/dl) or your distro's package manager. |
| **libsecret** | Stores the GitHub PAT in the OS keyring. Arch: `pacman -S libsecret`. Debian/Ubuntu: `apt install libsecret-1-dev`. Fedora: `dnf install libsecret`. |
| **A notification daemon** | Anything that speaks `org.freedesktop.Notifications`: dunst, mako, GNOME Shell, KDE Plasma, etc. |
| **A running D-Bus session** | Standard on any desktop session. Headless servers typically don't have one. |

## Install

### From source

**1. Clone the repository**

```bash
git clone https://github.com/sanguine59/ghlistend.git
cd ghlistend
```

**2. Build and install the binary**

```bash
go build -o ~/.local/bin/ghlistend ./daemon
```

This places the `ghlistend` binary in `~/.local/bin/`. That directory is the
standard per-user binary location on Linux and is not always added to `PATH`
automatically.

**3. Make sure `~/.local/bin` is in your PATH**

Check first:

```bash
echo $PATH
```

If `~/.local/bin` is not listed, add it to your shell's rc file:

```bash
# For bash
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.bashrc
source ~/.bashrc

# For zsh
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zshrc
source ~/.zshrc

# For fish
fish_add_path ~/.local/bin
```

**4. Verify the install**

```bash
ghlistend --help
```

You should see the command reference. If you still get `command not found`,
open a new terminal and try again — the PATH change only takes effect in new
shells, or after sourcing your rc file.

### Pre-built binaries

Not yet — release pipeline lands in `v0.1.0`.

## Usage

### 1. Get a Personal Access Token

Go to **GitHub → Settings → Developer settings → Personal access tokens → Fine-grained tokens**
(direct link: https://github.com/settings/personal-access-tokens/new).

Required permission: **Notifications → Read-only**. No other scopes are needed.
Copy the generated token — you won't be able to see it again.

### 2. Log in

```bash
ghlistend login
# GitHub PAT: ········   (typed silently)
# authenticated as @yourname
```

The token is validated against the GitHub API and then stored in the OS
keyring via libsecret. It is never written to disk in plaintext.

To pipe the token non-interactively (e.g. from a secrets manager or CI):

```bash
echo "$GITHUB_PAT" | ghlistend login
```

### 3. Run the daemon

**Foreground** (useful for testing — logs go to stderr):

```bash
ghlistend start
```

Press `Ctrl-C` to stop.

**Background via systemd user service** (recommended for daily use):

```bash
# Copy the unit file
mkdir -p ~/.config/systemd/user
cp daemon/systemd/ghlistend.service ~/.config/systemd/user/

# Reload systemd and enable the service
systemctl --user daemon-reload
systemctl --user enable --now ghlistend

# Confirm it's running
systemctl --user status ghlistend

# Tail the logs
journalctl --user -u ghlistend -f
```

The service will start automatically on login and restart on failure.

To stop or disable it:

```bash
systemctl --user stop ghlistend
systemctl --user disable ghlistend
```

### 4. Other commands

```bash
ghlistend status     # show authenticated user + last poll checkpoint
ghlistend logout     # remove the stored token from the keyring
ghlistend --help     # full command reference
```

### Flags

`ghlistend start` flags:

| Flag | Default | Description |
|---|---|---|
| `--notify-existing` | off | Fire toasts for notifications already unread when the daemon first starts. By default only new activity after first start is notified. |
| `--debug` | off | Include debug logs for unchanged polls and received notification counts. |
| `--config <path>` | `$XDG_CONFIG_HOME/ghlistend/config.toml` | Path to a custom config file. |

## File locations

| Purpose | Path |
|---|---|
| Token | OS keyring (`service=ghlistend`, `username=github-pat`) |
| State DB | `$XDG_STATE_HOME/ghlistend/state.db` (default `~/.local/state/ghlistend/state.db`) |
| Config | `$XDG_CONFIG_HOME/ghlistend/config.toml` (optional, default `~/.config/ghlistend/config.toml`) |
| Systemd unit | `~/.config/systemd/user/ghlistend.service` |

## Troubleshooting

**`command not found` after building**
`~/.local/bin` is not in your `PATH`. See step 3 of [Install](#from-source).

**`ghlistend login` fails with "token validation failed"**
The PAT is invalid or expired. Regenerate it on GitHub and run `ghlistend login` again.

**`ghlistend login` fails with "store token" error**
libsecret or a keyring daemon (gnome-keyring, kwallet) is not running. On
minimal installs you may need to start it manually or install it. Check with:
```bash
secret-tool store --label test service test username test
```

**No toasts appear but the daemon is running**
Run `ghlistend start --debug` in the foreground in place of the service.
Look for `no changes` or `received notifications` to see what the poller gets.

Check that a notification daemon is running (e.g. `dunst`, `mako`). Test
that D-Bus notifications work at all with:
```bash
notify-send "test" "hello"
```
If that also produces no toast, the issue is with your notification setup,
not ghlistend.

**Toasts appear for old notifications on restart**
Run without `--notify-existing` (the default). The daemon primes its seen
table on first run and only fires toasts for activity after that point.

## Limitations

Tracked in [GitHub Issues](https://github.com/sanguine59/ghlistend/issues).

## Development

Repo is a Go workspace:

```
ghlistend/
├── go.work               # workspace root
├── daemon/               # the daemon binary
│   ├── cmd/              # cobra commands (login, logout, start, status)
│   ├── internal/
│   │   ├── auth/         # keyring read/write
│   │   ├── notifier/     # D-Bus notification dispatch
│   │   ├── poller/       # GitHub API polling loop
│   │   └── store/        # SQLite state (seen threads, checkpoint)
│   └── systemd/          # example unit file
└── shared/               # placeholder for future cross-module code
```

### Run tests

All commands run from the **repo root** (where `go.work` lives):

```bash
go test ./daemon/...                        # unit + feature tests
go test -tags e2e ./daemon/e2e/...          # e2e tests (compile + drive the binary)
go test -race ./daemon/...                  # with the race detector
```

See the comments in `daemon/internal/poller/poller_test.go`,
`daemon/internal/store/store_test.go`, and `daemon/e2e/e2e_test.go` for
what each layer covers.

### Cross-compile

```bash
GOOS=linux GOARCH=arm64 go build -o ghlistend-arm64 ./daemon
```

Pure-Go SQLite driver means no CGO — the binary is fully static and has no
shared library dependencies at runtime.

## License

Apache License 2.0 — see [LICENSE](./LICENSE). The license includes an
explicit patent grant, so contributions can be incorporated without a
separate CLA.

## Contributing

See [CONTRIBUTING.md](./CONTRIBUTING.md) for the development setup,
PR-title convention, and pre-PR checklist.

The HIGH issues in [GitHub Issues](https://github.com/sanguine59/ghlistend/issues) are the
highest-leverage things to pick up — those PRs will be reviewed and merged
faster than drive-by refactors.
