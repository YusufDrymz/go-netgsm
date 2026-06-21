package netgsm

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	defaultBaseURL  = "https://api.netgsm.com.tr"
	defaultEncoding = "TR"
	defaultTimeout  = 30 * time.Second
)

// Config holds the NetGSM API credentials and the default approved sender.
type Config struct {
	UserCode string // NetGSM subscriber number / API sub-user
	Password string // API sub-user password
	Header   string // default approved sender name (msgheader)
}

// Client talks to the NetGSM SMS REST API. It is safe for concurrent use.
type Client struct {
	cfg      Config
	baseURL  string
	encoding string
	http     *http.Client
}

// New returns a Client configured with cfg and the given options.
func New(cfg Config, opts ...Option) *Client {
	c := &Client{
		cfg:      cfg,
		baseURL:  defaultBaseURL,
		encoding: defaultEncoding,
		http:     &http.Client{Timeout: defaultTimeout},
	}
	for _, o := range opts {
		o(c)
	}
	return c
}

// apiResponse is the common envelope NetGSM returns for SMS operations.
type apiResponse struct {
	Code        string     `json:"code"`
	JobID       flexString `json:"jobid"`
	Description string     `json:"description"`
}

func (c *Client) post(ctx context.Context, path string, payload any) (Result, error) {
	body, err := json.Marshal(payload)
	if err != nil {
		return Result{}, fmt.Errorf("netgsm: marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return Result{}, fmt.Errorf("netgsm: build request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Basic "+c.basicAuth())

	resp, err := c.http.Do(req)
	if err != nil {
		return Result{}, fmt.Errorf("netgsm: send request: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return Result{}, fmt.Errorf("netgsm: read response: %w", err)
	}

	// NetGSM carries the result code in the body for both 200 and 406.
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNotAcceptable {
		return Result{}, fmt.Errorf("netgsm: unexpected status %d: %s", resp.StatusCode, strings.TrimSpace(string(raw)))
	}

	var ar apiResponse
	if err := json.Unmarshal(raw, &ar); err != nil {
		return Result{}, fmt.Errorf("netgsm: decode response: %w", err)
	}
	if ar.Code != codeSuccess {
		return Result{}, errorForCode(ar.Code, ar.Description)
	}
	return Result{JobID: string(ar.JobID), Code: ar.Code}, nil
}

func (c *Client) basicAuth() string {
	return base64.StdEncoding.EncodeToString([]byte(c.cfg.UserCode + ":" + c.cfg.Password))
}

const codeSuccess = "00"

// flexString unmarshals a JSON value that may be either a string or a number
// (NetGSM returns jobid inconsistently) into a plain string.
type flexString string

func (f *flexString) UnmarshalJSON(b []byte) error {
	s := strings.Trim(string(b), `"`)
	if s == "null" {
		s = ""
	}
	*f = flexString(s)
	return nil
}
