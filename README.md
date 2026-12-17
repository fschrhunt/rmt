# rmt

A local terminal prompt for working on another machine. Commands run on the host; OpenCode and
Codex use their native local interfaces with their backends on the host.

```text
$ rmt mini

fschr@mini ~
❯ ls

fschr@mini ~/dev/my-project main*
❯ opencode

fschr@mini ~/dev/my-project main*
❯ exit
[rmt is exiting]
```

The local prompt is rmt's stock look: a machine and path line followed by `❯`, red after a failed
command. Git state is queried in the background and displayed on the next prompt when available.
`style = "inherit"` reads Pure colors and symbols from your local `.zshrc`, loaded
non-interactively. The layout stays the same, and the machine, directory, and Git status still
describe the remote host. Missing or unsupported settings use rmt's stock look.

The prompt starts in the host user's home directory. `cd`, shell variables, and the environment
persist until you disconnect. Pipes and redirection run on the host. Press Ctrl-D or type `exit`
to disconnect; rmt prints `[rmt is exiting]`. Exiting the native program or closing the terminal
disconnects that client. OpenCode and Codex keep control of their own managed services and saved
sessions. The rmt host service stays available for other devices.

## Installation

rmt supports macOS 13 or newer and Linux.
If Fish can't find an installation in `~/.local/bin`, run `fish_add_path ~/.local/bin`.

Build rmt with `./x build` and put `dist/rmt` in a permanent directory on your `PATH`. Once a
release and its Homebrew formula are published, these installation routes are available when
the repository is public:

```sh
curl -fsSL https://get.fschrhunt.com/rmt/install.sh | sh
```

To keep rmt current with [update](https://github.com/arocomputer/update), add its `.update` file:

```sh
curl -fsSL https://get.fschrhunt.com/rmt/rmt.update -o ~/.config/update/rmt.update
```

```sh
brew install fschrhunt/tap/rmt
```

The installer verifies the downloaded archive against `checksums.txt`; run it again to update. Homebrew
installations are updated with `brew upgrade rmt`; the formula lives in
[fschrhunt/homebrew-tap](https://github.com/fschrhunt/homebrew-tap). If you installed rmt from its own
repository's tap before, `brew update` tells you it has moved: run `brew uninstall rmt`,
`brew untap fschrhunt/rmt`, then `brew install fschrhunt/tap/rmt`. Replacing the binary does not restart a
running host service. See [release instructions](CONTRIBUTING.md#releases) for private releases
and optional GitHub provenance verification. Checksums detect corruption; the installer and
Homebrew trust their download source and do not verify GitHub attestations themselves.

## Configuration

Settings live in `~/.rmt/settings.toml`. Create the file on each machine as needed. All fields are optional:

```toml
listen = "127.0.0.1:47473"
programs = ["opencode", "codex"]
shell = "/bin/zsh"

[prompt]
# rmt's stock look
style = "pure"

# your own zsh prompt's colors and symbols
# style = "inherit"

[hosts]
mini = "https://mini.example:47473"
server = "https://192.168.1.10:47473"
```

`listen` controls the host service's HTTPS listener and defaults to `127.0.0.1:47473`, which only
this machine can reach. To connect from another device, bind the address that device can reach,
such as `listen = "mini:47473"` for a host name, `listen = "100.101.102.103:47473"` for a
Tailscale or VPN address, or `listen = "0.0.0.0:47473"` for every interface. Each of these exposes
the listener to the networks that address reaches; pair only devices you trust. `programs`
selects programs; both built-in programs and locally registered extension programs are enabled by
default.
`prompt.style` is `pure` (the default) or `inherit`.
`shell` is an absolute path to a Bourne-compatible shell, defaulting to the host service's
`$SHELL`, or `/bin/sh` when that is unset or Fish. You can still run `fish` in the remote
terminal. For zsh and bash, rmt loads `.zshrc` or `.bashrc` for ordinary host commands;
startup files receive no interactive input and may skip settings that require a terminal. `hosts` maps
local names to reachable HTTPS addresses. Without an entry, `rmt mini` connects to
`https://mini:47473`, using normal DNS or your network's name resolution. Use LAN, VPN, Tailscale,
or any other network that provides a reachable address; rmt does not configure networking or NAT.
Changes to host settings take effect when its service restarts. Host names can be changed while
keeping the same address and paired identity.

## Host service and pairing

Run `rmt status` to see the local host, its service registrations, and known hosts with their
pairing state. It does not start hosting or probe remote hosts.

Install rmt and the desired programs on each machine. The first `rmt <host>` sets up the
background service **on the machine where you run it** (macOS or Linux with systemd). This
doesn't install or start anything on the destination. To make a machine reachable before its
first outbound connection, run `rmt host enable` there. macOS may notify you when the service
is registered. Later connections leave existing services alone, including rmt hosts already
running under a different service name.

Use `rmt host disable` to stop the background service and prevent it from starting again at login.
This disconnects inbound clients but keeps your settings and pairings. Future connections won't
re-enable it. Run `rmt host enable` to resume hosting or retry a failed setup. An existing
`serve = false` setting still opts out of automatic setup, but doesn't block an explicit enable.

Install the binary somewhere permanent before enabling hosting. The service uses the `PATH` and
non-secret native configuration paths from when it was first enabled. Existing service files are
not rewritten. Environment-only credentials are not copied into the service file; use the program's
own host-side authentication or configure the service environment separately.

The host service listens on `127.0.0.1:47473` unless `listen` names another address, so reaching it
from another device needs both that address and a matching entry in the client's `hosts`. See
[SECURITY.md](SECURITY.md) for the exposure each listener choice creates and restart the service
after changing `listen`.

The first `rmt <host>` connection pairs automatically when `ssh <host>` reaches the same machine:
rmt runs `rmt --pair-code` there over SSH, receives a one-time code and the host's identity through
SSH's authenticated channel, and pairs over HTTPS pinned to that identity. SSH may prompt as usual;
the host needs rmt in `PATH` or in `~/.local/bin`, `/opt/homebrew/bin`, or `/usr/local/bin`. If
the SSH alias reaches a different machine than the rmt address, pairing fails rather than trusting it.

When SSH is unavailable, rmt prompts for manual pairing. On the host, open the private
`~/.rmt/pairing.json` file, compare its `verify` value with
the one shown locally, and enter its one-time code. Confirm the verification value through a trusted
channel. The code expires and disappears after successful pairing. Subsequent connections use a
saved credential and pinned host identity in the client's private config directory.

A paired device can execute commands with the host user's permissions. On the host,
`devices.json` in the same private directory lists paired devices. Remove a device's entire entry
to revoke it; the running service reloads the file and closes that device's active connections.
Use an editor that saves with an atomic rename. While the file is invalid, new requests are
denied; if it remains invalid for two seconds, active connections are closed. Keep it owner-only. To forget a host on a client, remove its entry from the
private `hosts.json` file; this alone does not revoke its host access.

On upgrade, rmt moves the previous `~/.config/rmt` files (or `$XDG_CONFIG_HOME/rmt`) into
`~/.rmt`, retaining the existing identity and pairing records. Stop the old host service before
the first run of the new version. If files conflict, rmt reports the conflict without replacing
them. The old control socket is recreated by the new service.

## Terminal behavior

Input editing and history happen locally. rmt colors shell syntax as you type and underlines
command names; this is a visual cue, not a check that a command exists on the host. Set `NO_COLOR`
to skip input highlighting. Bare `clear` clears the local screen in an interactive terminal.
Tab looks up remote paths and waits up to 75 ms for a
reply; on a slow link, press Tab again for the results. Command output streams from the host.
When input or output is piped, rmt suppresses prompts and sends its own diagnostics to stderr.
Pair a new host in an interactive terminal before using it in a pipe.
A slow live connection slows the stream rather than dropping output; if a write stalls for 15
seconds, the host drops the connection and retains only the normal replay window. The prompt uses ANSI colors only on a
terminal. At an interactive prompt, ordinary commands get a remote pseudo-terminal automatically.
Run `nvim`, `less`, or another terminal app directly: rmt forwards keystrokes and resizes and lets
your local terminal render the app. The command line itself is still edited locally, and rmt does
not predict keystrokes inside a running app. The persistent shell is driven by rmt, so it is not a
full login shell with job control, and its terminal doesn't suspend the shell on Ctrl-Z. Piped input
or output still uses a non-terminal shell.
Ctrl-C in a remote terminal is handled by the application or the terminal driver.
If a connection drops during a command, its outcome may be unknown; rmt does not replay it.
An active remote terminal command is not resumed on disconnect. For non-terminal commands, rmt
attempts to reconnect to the
same shell. The host retains its shell state and up to 1 MiB of output for 15 seconds; it reports
any lost output. Typing `exit` or closing a terminal tab normally ends the attachment immediately
instead of reserving it for reconnect. A shell command already running when the connection closes
is allowed to finish on the non-terminal path; an active pseudo-terminal is hung up. Native
backends manage their own running work.
After the grace period, an idle shell is cleaned up. If the rmt host restarts or the session
expires, rmt starts a new shell and tries to restore the last known directory. Supported native applications are `opencode` and `codex`, launched
as standalone commands. Their arguments are expanded on the host, and direct aliases such as `oc`
are recognized. rmt passes flags through unless an installed extension changes them; it does not
run arbitrary shell wrappers around these programs. Pipes and
compound commands around a native launch are not supported.
The host and client must use the same rmt protocol version. rmt checks that installed programs
support the capabilities needed for their role. On the host, OpenCode uses its native managed
service and Codex uses its native managed app-server daemon; rmt does not stop either on detach.
OpenCode must support its v2 managed-service commands. If its shared service is explicitly disabled,
rmt reports that setting instead of changing it. Its service address must use localhost or an IP
address belonging to the host. Native interfaces handle their own network interruptions and task
state; rmt does not replay or cancel their work.
If the prompt connection drops while a native client has an active proxied request, rmt keeps the
attachment available until that request ends. An idle attachment expires after the reconnect grace
period; reconnecting the native interface after a longer interruption may require relaunching it.

## Extensions

Put trusted Lua files in `~/.rmt/extensions/` to prepare launches or register custom native
programs. Extensions run on the device where they are installed. See the
[extension guide](docs/extensions.md) and [examples](docs/examples/extensions/) for the API and
client/host setup.

Run `rmt help` for the short usage. See [CONTRIBUTING.md](CONTRIBUTING.md) for development.
See [reliability validation](docs/validation.md) for client–host test coverage, opt-in loopback
measurements and their limitations.
