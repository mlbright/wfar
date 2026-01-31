package ntfy

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNewClient(t *testing.T) {
	t.Run("creates client with trimmed server URL", func(t *testing.T) {
		c := NewClient("https://ntfy.sh/", "mytopic", "token123")
		if c.serverURL != "https://ntfy.sh" {
			t.Errorf("expected serverURL 'https://ntfy.sh', got %q", c.serverURL)
		}
		if c.topic != "mytopic" {
			t.Errorf("expected topic 'mytopic', got %q", c.topic)
		}
		if c.accessToken != "token123" {
			t.Errorf("expected accessToken 'token123', got %q", c.accessToken)
		}
	})
}

func TestClient_Send(t *testing.T) {
	tests := []struct {
		name           string
		message        string
		title          string
		priority       int
		tags           []string
		accessToken    string
		serverStatus   int
		serverResponse string
		wantErr        bool
		checkRequest   func(t *testing.T, r *http.Request, body string)
	}{
		{
			name:         "basic message",
			message:      "Hello, world!",
			serverStatus: http.StatusOK,
			checkRequest: func(t *testing.T, r *http.Request, body string) {
				if body != "Hello, world!" {
					t.Errorf("expected body 'Hello, world!', got %q", body)
				}
				if r.Method != http.MethodPost {
					t.Errorf("expected POST method, got %s", r.Method)
				}
			},
		},
		{
			name:         "message with title",
			message:      "Test message",
			title:        "Test Title",
			serverStatus: http.StatusOK,
			checkRequest: func(t *testing.T, r *http.Request, body string) {
				if r.Header.Get("Title") != "Test Title" {
					t.Errorf("expected Title header 'Test Title', got %q", r.Header.Get("Title"))
				}
			},
		},
		{
			name:         "message with priority",
			message:      "Urgent!",
			priority:     5,
			serverStatus: http.StatusOK,
			checkRequest: func(t *testing.T, r *http.Request, body string) {
				if r.Header.Get("Priority") != "5" {
					t.Errorf("expected Priority header '5', got %q", r.Header.Get("Priority"))
				}
			},
		},
		{
			name:         "message with tags",
			message:      "Tagged message",
			tags:         []string{"warning", "skull"},
			serverStatus: http.StatusOK,
			checkRequest: func(t *testing.T, r *http.Request, body string) {
				if r.Header.Get("Tags") != "warning,skull" {
					t.Errorf("expected Tags header 'warning,skull', got %q", r.Header.Get("Tags"))
				}
			},
		},
		{
			name:         "message with auth token",
			message:      "Secret message",
			accessToken:  "tk_secret",
			serverStatus: http.StatusOK,
			checkRequest: func(t *testing.T, r *http.Request, body string) {
				if r.Header.Get("Authorization") != "Bearer tk_secret" {
					t.Errorf("expected Authorization header 'Bearer tk_secret', got %q", r.Header.Get("Authorization"))
				}
			},
		},
		{
			name:         "all options",
			message:      "Full message",
			title:        "Full Title",
			priority:     4,
			tags:         []string{"check"},
			accessToken:  "tk_all",
			serverStatus: http.StatusOK,
			checkRequest: func(t *testing.T, r *http.Request, body string) {
				if body != "Full message" {
					t.Errorf("expected body 'Full message', got %q", body)
				}
				if r.Header.Get("Title") != "Full Title" {
					t.Errorf("expected Title header 'Full Title', got %q", r.Header.Get("Title"))
				}
				if r.Header.Get("Priority") != "4" {
					t.Errorf("expected Priority header '4', got %q", r.Header.Get("Priority"))
				}
				if r.Header.Get("Tags") != "check" {
					t.Errorf("expected Tags header 'check', got %q", r.Header.Get("Tags"))
				}
				if r.Header.Get("Authorization") != "Bearer tk_all" {
					t.Errorf("expected Authorization header 'Bearer tk_all', got %q", r.Header.Get("Authorization"))
				}
			},
		},
		{
			name:         "invalid priority ignored",
			message:      "Test",
			priority:     0,
			serverStatus: http.StatusOK,
			checkRequest: func(t *testing.T, r *http.Request, body string) {
				if r.Header.Get("Priority") != "" {
					t.Errorf("expected no Priority header, got %q", r.Header.Get("Priority"))
				}
			},
		},
		{
			name:         "priority above 5 ignored",
			message:      "Test",
			priority:     10,
			serverStatus: http.StatusOK,
			checkRequest: func(t *testing.T, r *http.Request, body string) {
				if r.Header.Get("Priority") != "" {
					t.Errorf("expected no Priority header for invalid priority, got %q", r.Header.Get("Priority"))
				}
			},
		},
		{
			name:           "server error",
			message:        "Test",
			serverStatus:   http.StatusInternalServerError,
			serverResponse: "Internal Server Error",
			wantErr:        true,
		},
		{
			name:           "unauthorized",
			message:        "Test",
			serverStatus:   http.StatusUnauthorized,
			serverResponse: "Unauthorized",
			wantErr:        true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var capturedRequest *http.Request
			var capturedBody string

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				capturedRequest = r
				bodyBytes, _ := io.ReadAll(r.Body)
				capturedBody = string(bodyBytes)
				w.WriteHeader(tt.serverStatus)
				if tt.serverResponse != "" {
					w.Write([]byte(tt.serverResponse))
				}
			}))
			defer server.Close()

			client := NewClientWithHTTPClient(server.URL, "testtopic", tt.accessToken, server.Client())
			err := client.Send(tt.message, tt.title, tt.priority, tt.tags)

			if (err != nil) != tt.wantErr {
				t.Errorf("Send() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.checkRequest != nil && capturedRequest != nil {
				// Verify topic is in URL path
				if !strings.HasSuffix(capturedRequest.URL.Path, "/testtopic") {
					t.Errorf("expected URL path to end with '/testtopic', got %q", capturedRequest.URL.Path)
				}
				tt.checkRequest(t, capturedRequest, capturedBody)
			}
		})
	}
}

func TestClient_Send_NetworkError(t *testing.T) {
	client := NewClient("http://localhost:1", "topic", "")
	err := client.Send("test", "", 0, nil)
	if err == nil {
		t.Error("expected error for unreachable server")
	}
}
