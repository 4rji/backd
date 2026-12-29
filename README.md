<p align="center">
  <img src="backd.png" alt="backde main menu listing processes with active network connections" width="900">
</p>

# backd

`backd` is a small terminal tool written in Go that shows **which processes on your machine are talking to the network right now**. For every process with an established TCP connection or an open UDP socket it prints the PID, remote endpoint, the user that owns it and where its executable lives on disk. You can then drill into a single process to watch its resources, I/O and remote peers live, and kill it if needed.

It is handy for spotting unexpected outbound connections, such as a binary running from `/tmp` that phones home.

> The screenshot above uses made-up data. All IP addresses are from the RFC 5737 documentation ranges.

## Features

- Live list of processes with active connections (established TCP, plus UDP sockets), refreshed automatically.
- Each entry shows protocol, PID, remote endpoint, executable source and user.
- Jump to a process by list number, PID or part of its name.
- Activity view per process: state, parent, uptime, CPU, memory, RSS, threads, file descriptors, context switches, I/O totals and rates, TCP/UDP counts and remote peers.
- Kill the selected process with a two-step confirmation.
- Configurable refresh interval, from the command line or at runtime.
- Re-launches itself with `sudo` when it is not started as root, so it can see every process.
- Single-key controls (no Enter needed) on macOS, Linux and the BSDs.

## Requirements

- Go 1.26 or newer
- macOS, Linux or a BSD
- Root privileges (the tool re-runs itself through `sudo -E` automatically)

## Build and run

```bash
git clone https://github.com/4rji/backd.git
cd backd

go build -o backde .
./backde            # prompts for sudo if needed
```

To change the refresh interval (default: 10 seconds):

```bash
./backde -2             # refresh every 2 seconds
./backde -r 5           # same as --refresh 5
./backde --refresh=30
./backde 0              # disable auto-refresh, rescan manually with Enter
```

With `go run`, pass the flags after `--`:

```bash
go run . -- -2
```

## Usage

### Main menu

| Input | Action |
| --- | --- |
| `1`, `2`, ... | Open the process at that list position |
| PID | Open that process directly |
| Name or part of a name | Open the first running process whose name contains it |
| `Enter` | Rescan now |
| `t` | Change the refresh interval |
| `?` | Show help |
| `q` | Quit |

### Activity view

| Key | Action |
| --- | --- |
| `Enter` / `r` | Back to the main menu |
| `k`, then `Enter` | Kill the process (arm, then confirm) |
| `t` | Change the refresh interval |
| `?` | Show help |
| `q` | Quit |

### Source column

The `Source` column classifies each process by the location of its executable, which makes unusual binaries stand out:

| Value | Executable location |
| --- | --- |
| `tmp` | `/tmp`, `/var/tmp`, `/private/tmp`, `/dev/shm` |
| `home` | `/Users`, `/home`, `/root` |
| `usr` | `/usr/local`, `/opt`, `/snap`, `/Applications` |
| `sys` | `/bin`, `/sbin`, `/usr/bin`, `/usr/sbin`, `/usr/libexec`, `/System` |
| `unk` | Anything else, or the path could not be read |

### Filtering rules

- TCP connections are listed only when `ESTABLISHED` and not pointing to `127.0.0.1`.
- UDP sockets are listed with their remote peer if they have one, otherwise with their local address.
- `firefox`, `chrome` and `google-chrome` are hidden to keep the list readable.
- Each process appears once, even if it holds several connections.

### Logging

Every scan (main menu and activity view) is appended to `backde.log` in the current working directory. The file contains process names, users and remote addresses, so keep it out of version control.

## Other variants

The repository also contains a few simpler, standalone monitors:

| Directory | Description |
| --- | --- |
| `backd-simple/` | One-shot dump of established TCP connections with process details. Has its own `go.mod`; run it with `cd backd-simple && go run .` |
| `backd-simple2/` | Continuous monitor that scans every 5 seconds and writes to stdout and `backd.log` |
| `backd-udp/` | Continuous TCP + UDP monitor that only reports UDP sockets with a real peer and skips noisy services such as mDNS, SSDP and KDE Connect |

## Development

```bash
gofmt -l .
go vet ./...
go test ./...
```

Tests live in `backde_test.go` and cover command parsing, key handling, source classification and activity-view rendering.

## Security notes

- The tool needs root to inspect other users' processes. Review the code before running it with elevated privileges.
- Killing a process from the activity view is immediate once confirmed. Double-check the PID first.
