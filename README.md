# wfar

**Wait For And Run**: a small shell script that waits for a running process to exit, sends a notification via [ntfy](https://ntfy.sh), and optionally runs a follow-up command.

## Features

- 🔍 **Process Monitoring**: waits on an already-running process by PID, including processes owned by other users
- ⚡ **No Polling Where Possible**: uses `waitpid` on Linux and `caffeinate -w` on macOS, so it reacts as soon as the process exits
- 📬 **Push Notifications**: sends to ntfy.sh or a self-hosted ntfy server
- 🔐 **Authentication Support**: ntfy access tokens for private topics
- ▶️ **Follow-up Command**: runs a command after the process exits, even if the notification fails

## Requirements

- POSIX `sh`, `ps` and `curl`
- One of:
  - **Linux**: `waitpid` from util-linux 2.39 or later (on Ubuntu 24.04 it's in the `util-linux-extra` package)
  - **macOS**: `caffeinate`, which is built in
  - **Anything else**: no extra tools; wfar checks the process once a second

## Installation

```bash
git clone https://github.com/mlbright/wfar.git
cd wfar
make install                 # installs to /usr/local/bin
make install PREFIX=~/.local # or somewhere you don't need sudo for
```

Or copy `wfar` anywhere on your `PATH`.

## Usage

```bash
wfar PID TOPIC [command [args...]]
```

| Argument | Description |
|----------|-------------|
| `PID` | Process ID to wait for |
| `TOPIC` | ntfy topic to send the notification to |
| `command [args...]` | Optional follow-up command, run after the process exits |

Notification settings come from environment variables:

| Variable | Default | Description |
|----------|---------|-------------|
| `NTFY_SERVER` | `https://ntfy.sh` | ntfy server URL |
| `NTFY_TOKEN` | *(none)* | ntfy access token |
| `NTFY_TITLE` | *(none)* | Notification title |
| `NTFY_PRIORITY` | `3` | Notification priority (1-5) |
| `NTFY_MESSAGE` | `Process {PID} exited` | Notification message |

Exit status: `1` if the process doesn't exist, `2` on a usage error. With a follow-up command, wfar exits with that command's status; without one, `0`. A failed notification prints a warning but doesn't change the exit status.

## Examples

### Basic Usage

Wait for a process to exit and send a notification:

```bash
wfar 12345 myalerts
```

### Custom Message and Follow-up Command

Wait for a build process, send a custom notification, then run deployment:

```bash
NTFY_MESSAGE="Build complete" wfar 12345 myalerts make deploy
```

### Self-Hosted ntfy with Authentication

```bash
NTFY_SERVER=https://ntfy.example.com NTFY_TOKEN=tk_secret wfar 12345 builds
```

### Find the PID by Name

```bash
wfar "$(pgrep -n rsync)" jobs
```

## Use Cases

- **Build Monitoring**: get notified when a long compile finishes
- **Deployment Pipelines**: trigger the next step after a process completes
- **Batch Jobs**: know when background tasks complete
- **Remote Processes**: get push notifications on your phone

If you're starting the job yourself, you don't need wfar: `make build; curl -d done ntfy.sh/mytopic; make deploy` does the same thing.

## Development

```bash
make test  # requires python3, for a fake ntfy server
make lint  # requires shellcheck
```

The tests run each wait strategy (`waitpid`, `caffeinate`, polling) through a minimal `PATH` with a fake `uname`, so all three are covered on any OS.

## License

MIT
