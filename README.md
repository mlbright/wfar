# wfar

**Wait For And Run** — A CLI tool that waits for a process to exit, sends a notification via [ntfy](https://ntfy.sh), and optionally executes a follow-up command.

## Features

- 🔍 **Process Monitoring** — Polls for process exit using the process ID
- 📬 **Push Notifications** — Sends notifications via ntfy.sh or self-hosted ntfy servers
- 🔐 **Authentication Support** — Supports ntfy access tokens for private topics
- ⚡ **Command Execution** — Optionally runs a command after the process exits
- 🎯 **Configurable** — Customizable polling interval, message, title, and priority

## Installation

### From Source

Requires Go 1.22 or later.

```bash
git clone https://github.com/mlbright/wfar.git
cd wfar
make build
```

Or install directly to your `$GOPATH/bin`:

```bash
make install
```

## Usage

```bash
wfar --pid <pid> --topic <topic> [options]
```

### Required Flags

| Flag | Description |
|------|-------------|
| `--pid <pid>` | Process ID to wait for |
| `--topic <topic>` | ntfy topic to send notification to |

### Optional Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--server <url>` | `https://ntfy.sh` | ntfy server URL |
| `--title <title>` | *(none)* | Notification title |
| `--priority <1-5>` | `3` | Notification priority |
| `--token <token>` | *(none)* | ntfy access token for authentication |
| `--message <msg>` | `Process {pid} exited` | Custom notification message |
| `--interval <dur>` | `100ms` | Polling interval |
| `--exec <cmd>` | *(none)* | Command to execute after process exits |

## Examples

### Basic Usage

Wait for a process to exit and send a notification:

```bash
wfar --pid 12345 --topic myalerts
```

### Custom Message and Follow-up Command

Wait for a build process, send a custom notification, then run deployment:

```bash
wfar --pid 12345 --topic myalerts --message "Build complete" --exec "make deploy"
```

### Self-Hosted ntfy with Authentication

Use a self-hosted ntfy server with token authentication:

```bash
wfar --pid 12345 --topic builds --server https://ntfy.example.com --token tk_secret
```

### Long-Running Process with Custom Interval

Monitor a long-running process with a slower polling interval:

```bash
wfar --pid 12345 --topic jobs --interval 5s --title "Job Finished"
```

## Use Cases

- **Build Monitoring** — Get notified when a long compile finishes
- **Deployment Pipelines** — Trigger the next step after a process completes
- **Batch Jobs** — Know when background tasks complete
- **Remote Processes** — Monitor processes and get push notifications on your phone

## Development

### Run Tests

```bash
make test
```

### Run Tests with Coverage

```bash
make test-coverage
```

### Format and Lint

```bash
make fmt
make vet
make lint  # requires golangci-lint
```

### Run All Checks

```bash
make check
```

## License

MIT
