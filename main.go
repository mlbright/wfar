// wfar (wait-for-and-run) waits for a process to exit, sends an ntfy notification,
// and optionally executes a command.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"syscall"
	"time"

	"github.com/mlbright/wfar/ntfy"
)

// Config holds the CLI configuration.
type Config struct {
	PID      int
	Topic    string
	Server   string
	Title    string
	Priority int
	Token    string
	Message  string
	Interval time.Duration
	Exec     string
}

// Exit codes
const (
	ExitSuccess = 0
	ExitError   = 1
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr *os.File) int {
	cfg, err := parseFlags(args)
	if err != nil {
		fmt.Fprintf(stderr, "Error: %v\n", err)
		return ExitError
	}

	if err := validateConfig(cfg); err != nil {
		fmt.Fprintf(stderr, "Error: %v\n", err)
		return ExitError
	}

	// Fail fast: check if process exists
	if !processExists(cfg.PID) {
		fmt.Fprintf(stderr, "Error: process %d does not exist\n", cfg.PID)
		return ExitError
	}

	fmt.Fprintf(stdout, "Waiting for process %d to exit...\n", cfg.PID)

	// Poll until process exits
	waitForProcessExit(cfg.PID, cfg.Interval)

	fmt.Fprintf(stdout, "Process %d exited\n", cfg.PID)

	// Send ntfy notification
	message := cfg.Message
	if message == "" {
		message = fmt.Sprintf("Process %d exited", cfg.PID)
	}

	client := ntfy.NewClient(cfg.Server, cfg.Topic, cfg.Token)
	if err := client.Send(message, cfg.Title, cfg.Priority, nil); err != nil {
		fmt.Fprintf(stderr, "Warning: failed to send notification: %v\n", err)
	} else {
		fmt.Fprintf(stdout, "Notification sent to %s/%s\n", cfg.Server, cfg.Topic)
	}

	// Execute command if provided
	if cfg.Exec != "" {
		fmt.Fprintf(stdout, "Executing: %s\n", cfg.Exec)
		if err := executeCommand(cfg.Exec); err != nil {
			fmt.Fprintf(stderr, "Error executing command: %v\n", err)
			return ExitError
		}
	}

	return ExitSuccess
}

func parseFlags(args []string) (*Config, error) {
	fs := flag.NewFlagSet("wfar", flag.ContinueOnError)

	cfg := &Config{}

	fs.IntVar(&cfg.PID, "pid", 0, "Process ID to wait for (required)")
	fs.StringVar(&cfg.Topic, "topic", "", "ntfy topic to send notification to (required)")
	fs.StringVar(&cfg.Server, "server", "https://ntfy.sh", "ntfy server URL")
	fs.StringVar(&cfg.Title, "title", "", "Notification title")
	fs.IntVar(&cfg.Priority, "priority", 3, "Notification priority (1-5)")
	fs.StringVar(&cfg.Token, "token", "", "ntfy access token for authentication")
	fs.StringVar(&cfg.Message, "message", "", "Notification message (default: 'Process {pid} exited')")
	fs.DurationVar(&cfg.Interval, "interval", 100*time.Millisecond, "Polling interval")
	fs.StringVar(&cfg.Exec, "exec", "", "Command to execute after process exits")

	if err := fs.Parse(args); err != nil {
		return nil, err
	}

	return cfg, nil
}

func validateConfig(cfg *Config) error {
	if cfg.PID <= 0 {
		return errors.New("--pid is required and must be a positive integer")
	}
	if cfg.Topic == "" {
		return errors.New("--topic is required")
	}
	if cfg.Priority < 1 || cfg.Priority > 5 {
		return errors.New("--priority must be between 1 and 5")
	}
	if cfg.Interval <= 0 {
		return errors.New("--interval must be positive")
	}
	return nil
}

// processExists checks if a process with the given PID exists.
// Uses syscall.Kill with signal 0, which doesn't send a signal but checks if the process exists.
func processExists(pid int) bool {
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}

// waitForProcessExit polls until the process with the given PID no longer exists.
func waitForProcessExit(pid int, interval time.Duration) {
	for processExists(pid) {
		time.Sleep(interval)
	}
}

// executeCommand runs a shell command.
func executeCommand(cmdStr string) error {
	// Use shell to execute the command for proper argument parsing
	cmd := exec.Command("sh", "-c", cmdStr)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// For testing: allow overriding processExists
var processExistsFunc = processExists

func init() {
	// This allows tests to override the function
	_ = processExistsFunc
}

// Usage prints usage information.
func Usage() string {
	return `wfar - wait for a process to exit and send notification

Usage:
  wfar --pid <pid> --topic <topic> [options]

Required Flags:
  --pid <pid>       Process ID to wait for
  --topic <topic>   ntfy topic to send notification to

Optional Flags:
  --server <url>    ntfy server URL (default: https://ntfy.sh)
  --title <title>   Notification title
  --priority <1-5>  Notification priority (default: 3)
  --token <token>   ntfy access token for authentication
  --message <msg>   Custom notification message
  --interval <dur>  Polling interval (default: 100ms)
  --exec <cmd>      Command to execute after process exits

Examples:
  # Wait for process and notify
  wfar --pid 12345 --topic myalerts

  # Wait for process, notify with custom message, then run cleanup
  wfar --pid 12345 --topic myalerts --message "Build complete" --exec "make deploy"

  # Use self-hosted ntfy with auth
  wfar --pid 12345 --topic builds --server https://ntfy.example.com --token tk_secret
`
}
