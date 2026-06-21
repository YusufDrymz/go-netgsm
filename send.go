package netgsm

import (
	"context"
	"errors"
	"time"
)

// dateLayout is NetGSM's scheduled-send format: ddMMyyyyHHmm.
const dateLayout = "020120061504"

// SMS is a send request: the same Text is delivered to every number in To.
type SMS struct {
	To      []string
	Text    string
	Header  string    // optional; overrides Config.Header
	StartAt time.Time // optional; schedule start (zero = send now)
	StopAt  time.Time // optional; schedule stop
}

// OTP is a one-time-password send request to a single number.
type OTP struct {
	To     string
	Text   string
	Header string // optional; overrides Config.Header
}

// Result is a successful send outcome.
type Result struct {
	JobID string // NetGSM job/bulk id, for later report queries
	Code  string // raw success code ("00")
}

type message struct {
	Msg string `json:"msg"`
	No  string `json:"no"`
}

type sendRequest struct {
	Header    string    `json:"msgheader"`
	Encoding  string    `json:"encoding"`
	StartDate string    `json:"startdate,omitempty"`
	StopDate  string    `json:"stopdate,omitempty"`
	Messages  []message `json:"messages"`
}

// ErrNoRecipients and ErrEmptyMessage are returned for invalid input before any
// HTTP call is made.
var (
	ErrNoRecipients = errors.New("netgsm: no recipients")
	ErrEmptyMessage = errors.New("netgsm: empty message")
)

// Send delivers Text to every number in sms.To and returns the job id.
func (c *Client) Send(ctx context.Context, sms SMS) (Result, error) {
	if len(sms.To) == 0 {
		return Result{}, ErrNoRecipients
	}
	if sms.Text == "" {
		return Result{}, ErrEmptyMessage
	}

	msgs := make([]message, len(sms.To))
	for i, no := range sms.To {
		msgs[i] = message{Msg: sms.Text, No: no}
	}

	req := sendRequest{
		Header:   c.headerOr(sms.Header),
		Encoding: c.encoding,
		Messages: msgs,
	}
	if !sms.StartAt.IsZero() {
		req.StartDate = sms.StartAt.Format(dateLayout)
	}
	if !sms.StopAt.IsZero() {
		req.StopDate = sms.StopAt.Format(dateLayout)
	}

	return c.post(ctx, "/sms/rest/v2/send", req)
}

// SendOTP sends a one-time-password message through the dedicated OTP endpoint.
func (c *Client) SendOTP(ctx context.Context, otp OTP) (Result, error) {
	if otp.To == "" {
		return Result{}, ErrNoRecipients
	}
	if otp.Text == "" {
		return Result{}, ErrEmptyMessage
	}

	req := sendRequest{
		Header:   c.headerOr(otp.Header),
		Encoding: c.encoding,
		Messages: []message{{Msg: otp.Text, No: otp.To}},
	}
	return c.post(ctx, "/sms/rest/v2/otp", req)
}

func (c *Client) headerOr(override string) string {
	if override != "" {
		return override
	}
	return c.cfg.Header
}
