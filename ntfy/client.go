// Package ntfy provides a client for sending notifications via ntfy.sh or self-hosted ntfy servers.
package ntfy

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

// Client represents an ntfy notification client.
type Client struct {
	serverURL   string
	topic       string
	accessToken string
	httpClient  *http.Client
}

// NewClient creates a new ntfy client.
// serverURL is the ntfy server URL (e.g., "https://ntfy.sh").
// topic is the notification topic/channel.
// accessToken is optional Bearer token for authentication (empty string for no auth).
func NewClient(serverURL, topic, accessToken string) *Client {
	return &Client{
		serverURL:   strings.TrimSuffix(serverURL, "/"),
		topic:       topic,
		accessToken: accessToken,
		httpClient:  &http.Client{},
	}
}

// NewClientWithHTTPClient creates a new ntfy client with a custom HTTP client.
// Useful for testing with mock servers.
func NewClientWithHTTPClient(serverURL, topic, accessToken string, httpClient *http.Client) *Client {
	c := NewClient(serverURL, topic, accessToken)
	c.httpClient = httpClient
	return c
}

// Send sends a notification to the configured ntfy topic.
// message is the notification body (required).
// title is the notification title (optional, pass empty string to omit).
// priority is the notification priority 1-5 (0 or negative uses default).
// tags are optional emoji shortcodes or labels.
func (c *Client) Send(message, title string, priority int, tags []string) error {
	url := fmt.Sprintf("%s/%s", c.serverURL, c.topic)

	req, err := http.NewRequest(http.MethodPost, url, strings.NewReader(message))
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Content-Type", "text/plain")

	if title != "" {
		req.Header.Set("Title", title)
	}
	if priority > 0 && priority <= 5 {
		req.Header.Set("Priority", fmt.Sprintf("%d", priority))
	}
	if len(tags) > 0 {
		req.Header.Set("Tags", strings.Join(tags, ","))
	}
	if c.accessToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.accessToken)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("sending request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("ntfy error (status %d): %s", resp.StatusCode, string(body))
	}

	return nil
}
