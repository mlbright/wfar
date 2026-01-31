package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestParseFlags(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    *Config
		wantErr bool
	}{
		{
			name: "all flags",
			args: []string{
				"--pid", "1234",
				"--topic", "mytopic",
				"--server", "https://custom.ntfy.sh",
				"--title", "My Title",
				"--priority", "5",
				"--token", "tk_secret",
				"--message", "Custom message",
				"--interval", "200ms",
				"--exec", "echo done",
			},
			want: &Config{
				PID:      1234,
				Topic:    "mytopic",
				Server:   "https://custom.ntfy.sh",
				Title:    "My Title",
				Priority: 5,
				Token:    "tk_secret",
				Message:  "Custom message",
				Interval: 200 * time.Millisecond,
				Exec:     "echo done",
			},
		},
		{
			name: "required flags only with defaults",
			args: []string{
				"--pid", "5678",
				"--topic", "alerts",
			},
			want: &Config{
				PID:      5678,
				Topic:    "alerts",
				Server:   "https://ntfy.sh",
				Priority: 3,
				Interval: 100 * time.Millisecond,
			},
		},
		{
			name:    "invalid flag",
			args:    []string{"--invalid"},
			wantErr: true,
		},
		{
			name:    "invalid pid type",
			args:    []string{"--pid", "notanumber", "--topic", "test"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseFlags(tt.args)
			if (err != nil) != tt.wantErr {
				t.Errorf("parseFlags() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr {
				return
			}
			if got.PID != tt.want.PID {
				t.Errorf("PID = %v, want %v", got.PID, tt.want.PID)
			}
			if got.Topic != tt.want.Topic {
				t.Errorf("Topic = %v, want %v", got.Topic, tt.want.Topic)
			}
			if got.Server != tt.want.Server {
				t.Errorf("Server = %v, want %v", got.Server, tt.want.Server)
			}
			if got.Title != tt.want.Title {
				t.Errorf("Title = %v, want %v", got.Title, tt.want.Title)
			}
			if got.Priority != tt.want.Priority {
				t.Errorf("Priority = %v, want %v", got.Priority, tt.want.Priority)
			}
			if got.Token != tt.want.Token {
				t.Errorf("Token = %v, want %v", got.Token, tt.want.Token)
			}
			if got.Message != tt.want.Message {
				t.Errorf("Message = %v, want %v", got.Message, tt.want.Message)
			}
			if got.Interval != tt.want.Interval {
				t.Errorf("Interval = %v, want %v", got.Interval, tt.want.Interval)
			}
			if got.Exec != tt.want.Exec {
				t.Errorf("Exec = %v, want %v", got.Exec, tt.want.Exec)
			}
		})
	}
}

func TestValidateConfig(t *testing.T) {
	tests := []struct {
		name    string
		cfg     *Config
		wantErr string
	}{
		{
			name: "valid config",
			cfg: &Config{
				PID:      1234,
				Topic:    "mytopic",
				Server:   "https://ntfy.sh",
				Priority: 3,
				Interval: 100 * time.Millisecond,
			},
			wantErr: "",
		},
		{
			name: "missing pid",
			cfg: &Config{
				PID:      0,
				Topic:    "mytopic",
				Priority: 3,
				Interval: 100 * time.Millisecond,
			},
			wantErr: "--pid is required",
		},
		{
			name: "negative pid",
			cfg: &Config{
				PID:      -1,
				Topic:    "mytopic",
				Priority: 3,
				Interval: 100 * time.Millisecond,
			},
			wantErr: "--pid is required",
		},
		{
			name: "missing topic",
			cfg: &Config{
				PID:      1234,
				Topic:    "",
				Priority: 3,
				Interval: 100 * time.Millisecond,
			},
			wantErr: "--topic is required",
		},
		{
			name: "priority too low",
			cfg: &Config{
				PID:      1234,
				Topic:    "mytopic",
				Priority: 0,
				Interval: 100 * time.Millisecond,
			},
			wantErr: "--priority must be between 1 and 5",
		},
		{
			name: "priority too high",
			cfg: &Config{
				PID:      1234,
				Topic:    "mytopic",
				Priority: 6,
				Interval: 100 * time.Millisecond,
			},
			wantErr: "--priority must be between 1 and 5",
		},
		{
			name: "zero interval",
			cfg: &Config{
				PID:      1234,
				Topic:    "mytopic",
				Priority: 3,
				Interval: 0,
			},
			wantErr: "--interval must be positive",
		},
		{
			name: "negative interval",
			cfg: &Config{
				PID:      1234,
				Topic:    "mytopic",
				Priority: 3,
				Interval: -1 * time.Millisecond,
			},
			wantErr: "--interval must be positive",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateConfig(tt.cfg)
			if tt.wantErr == "" {
				if err != nil {
					t.Errorf("validateConfig() error = %v, want nil", err)
				}
			} else {
				if err == nil {
					t.Errorf("validateConfig() error = nil, want error containing %q", tt.wantErr)
				} else if !strings.Contains(err.Error(), tt.wantErr) {
					t.Errorf("validateConfig() error = %v, want error containing %q", err, tt.wantErr)
				}
			}
		})
	}
}

func TestProcessExists(t *testing.T) {
	t.Run("current process exists", func(t *testing.T) {
		pid := os.Getpid()
		if !processExists(pid) {
			t.Errorf("processExists(%d) = false, want true for current process", pid)
		}
	})

	t.Run("non-existent process", func(t *testing.T) {
		// Use a very high PID that's unlikely to exist
		// On most systems, PID 4194304 (2^22) is beyond the max PID
		if processExists(4194304) {
			t.Skip("Unexpectedly found process with PID 4194304")
		}
	})

	t.Run("init process exists", func(t *testing.T) {
		// PID 1 should always exist (init/systemd/launchd)
		if !processExists(1) {
			t.Error("processExists(1) = false, want true for init process")
		}
	})
}

func TestRun_InvalidPID(t *testing.T) {
	// Create mock ntfy server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	stdout := createTempFile(t)
	stderr := createTempFile(t)
	defer stdout.Close()
	defer stderr.Close()

	args := []string{
		"--pid", "4194304", // Non-existent PID
		"--topic", "test",
		"--server", server.URL,
	}

	exitCode := run(args, stdout, stderr)
	if exitCode != ExitError {
		t.Errorf("run() = %d, want %d for non-existent PID", exitCode, ExitError)
	}

	stderr.Seek(0, 0)
	stderrContent, _ := io.ReadAll(stderr)
	if !strings.Contains(string(stderrContent), "does not exist") {
		t.Errorf("stderr = %q, want to contain 'does not exist'", stderrContent)
	}
}

func TestRun_MissingRequiredFlags(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantStderr string
	}{
		{
			name:       "missing pid",
			args:       []string{"--topic", "test"},
			wantStderr: "--pid is required",
		},
		{
			name:       "missing topic",
			args:       []string{"--pid", "1"},
			wantStderr: "--topic is required",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout := createTempFile(t)
			stderr := createTempFile(t)
			defer stdout.Close()
			defer stderr.Close()

			exitCode := run(tt.args, stdout, stderr)
			if exitCode != ExitError {
				t.Errorf("run() = %d, want %d", exitCode, ExitError)
			}

			stderr.Seek(0, 0)
			stderrContent, _ := io.ReadAll(stderr)
			if !strings.Contains(string(stderrContent), tt.wantStderr) {
				t.Errorf("stderr = %q, want to contain %q", stderrContent, tt.wantStderr)
			}
		})
	}
}

func TestExecuteCommand(t *testing.T) {
	t.Run("successful command", func(t *testing.T) {
		err := executeCommand("echo hello")
		if err != nil {
			t.Errorf("executeCommand() error = %v, want nil", err)
		}
	})

	t.Run("failed command", func(t *testing.T) {
		err := executeCommand("exit 1")
		if err == nil {
			t.Error("executeCommand() error = nil, want error for failed command")
		}
	})

	t.Run("command with arguments", func(t *testing.T) {
		err := executeCommand("echo 'hello world'")
		if err != nil {
			t.Errorf("executeCommand() error = %v, want nil", err)
		}
	})
}

func TestUsage(t *testing.T) {
	usage := Usage()
	requiredParts := []string{
		"wfar",
		"--pid",
		"--topic",
		"--server",
		"--exec",
		"Examples",
	}

	for _, part := range requiredParts {
		if !strings.Contains(usage, part) {
			t.Errorf("Usage() should contain %q", part)
		}
	}
}

// createTempFile creates a temporary file for capturing output in tests.
func createTempFile(t *testing.T) *os.File {
	t.Helper()
	f, err := os.CreateTemp("", "wfar-test-*")
	if err != nil {
		t.Fatalf("failed to create temp file: %v", err)
	}
	t.Cleanup(func() {
		os.Remove(f.Name())
	})
	return f
}

// TestIntegration_WaitAndNotify tests the full flow with a short-lived process.
func TestIntegration_WaitAndNotify(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	// Create mock ntfy server
	var receivedMessage bytes.Buffer
	var receivedTitle string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.Copy(&receivedMessage, r.Body)
		receivedTitle = r.Header.Get("Title")
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	// Start a short-lived process using /bin/sh -c for more reliable exit
	cmd := exec.Command("/bin/sh", "-c", "exit 0")
	if err := cmd.Start(); err != nil {
		t.Fatalf("failed to start test process: %v", err)
	}
	pid := cmd.Process.Pid

	// Wait for the process in a separate goroutine to reap it
	done := make(chan struct{})
	go func() {
		cmd.Wait()
		close(done)
	}()

	stdout := createTempFile(t)
	stderr := createTempFile(t)
	defer stdout.Close()
	defer stderr.Close()

	args := []string{
		"--pid", fmt.Sprintf("%d", pid),
		"--topic", "test",
		"--server", server.URL,
		"--title", "Process Done",
		"--interval", "10ms",
	}

	// Run with timeout
	resultChan := make(chan int, 1)
	go func() {
		resultChan <- run(args, stdout, stderr)
	}()

	select {
	case exitCode := <-resultChan:
		if exitCode != ExitSuccess {
			stderr.Seek(0, 0)
			stderrContent, _ := io.ReadAll(stderr)
			t.Errorf("run() = %d, want %d, stderr: %s", exitCode, ExitSuccess, stderrContent)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("test timed out waiting for run() to complete")
	}

	// Wait for process reaping to complete
	<-done

	if !strings.Contains(receivedMessage.String(), "exited") {
		t.Errorf("notification message = %q, want to contain 'exited'", receivedMessage.String())
	}

	if receivedTitle != "Process Done" {
		t.Errorf("notification title = %q, want 'Process Done'", receivedTitle)
	}
}

// startShortLivedProcess starts a process that exits after a brief sleep.
func startShortLivedProcess(t *testing.T) *exec.Cmd {
	t.Helper()
	cmd := exec.Command("sleep", "0.1")
	if err := cmd.Start(); err != nil {
		t.Fatalf("failed to start test process: %v", err)
	}
	return cmd
}
