package netgsm

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func testClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return New(
		Config{UserCode: "user", Password: "pass", Header: "HEADER"},
		WithBaseURL(srv.URL),
		WithHTTPClient(srv.Client()),
	)
}

func TestSend_BuildsRequest(t *testing.T) {
	var (
		gotPath   string
		gotMethod string
		gotAuth   string
		gotType   string
		gotBody   sendRequest
	)
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath, gotMethod = r.URL.Path, r.Method
		gotAuth = r.Header.Get("Authorization")
		gotType = r.Header.Get("Content-Type")
		body, _ := io.ReadAll(r.Body)
		require.NoError(t, json.Unmarshal(body, &gotBody))
		_, _ = io.WriteString(w, `{"code":"00","jobid":"987654"}`)
	})

	res, err := c.Send(context.Background(), SMS{
		To:   []string{"5301112233", "5304445566"},
		Text: "Merhaba",
	})

	require.NoError(t, err)
	assert.Equal(t, "987654", res.JobID)
	assert.Equal(t, "/sms/rest/v2/send", gotPath)
	assert.Equal(t, http.MethodPost, gotMethod)
	assert.Equal(t, "application/json", gotType)
	assert.Equal(t, "Basic "+base64.StdEncoding.EncodeToString([]byte("user:pass")), gotAuth)
	assert.Equal(t, "HEADER", gotBody.Header)
	assert.Equal(t, "TR", gotBody.Encoding)
	assert.Equal(t, []message{{Msg: "Merhaba", No: "5301112233"}, {Msg: "Merhaba", No: "5304445566"}}, gotBody.Messages)
	assert.Empty(t, gotBody.StartDate)
}

func TestSend_ScheduledAndHeaderOverride(t *testing.T) {
	var gotBody sendRequest
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &gotBody)
		_, _ = io.WriteString(w, `{"code":"00","jobid":"1"}`)
	})

	start := time.Date(2026, 6, 21, 15, 30, 0, 0, time.UTC)
	stop := time.Date(2026, 6, 21, 16, 30, 0, 0, time.UTC)
	_, err := c.Send(context.Background(), SMS{
		To:      []string{"5301112233"},
		Text:    "x",
		Header:  "OTHER",
		StartAt: start,
		StopAt:  stop,
	})

	require.NoError(t, err)
	assert.Equal(t, "OTHER", gotBody.Header)
	assert.Equal(t, "210620261530", gotBody.StartDate)
	assert.Equal(t, "210620261630", gotBody.StopDate)
}

func TestSendOTP_UsesOTPEndpoint(t *testing.T) {
	var gotPath string
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_, _ = io.WriteString(w, `{"code":"00","jobid":"42"}`)
	})

	res, err := c.SendOTP(context.Background(), OTP{To: "5301112233", Text: "Kod: 1234"})

	require.NoError(t, err)
	assert.Equal(t, "/sms/rest/v2/otp", gotPath)
	assert.Equal(t, "42", res.JobID)
}

func TestSend_NumericJobID(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"code":"00","jobid":123456}`)
	})
	res, err := c.Send(context.Background(), SMS{To: []string{"5301112233"}, Text: "x"})
	require.NoError(t, err)
	assert.Equal(t, "123456", res.JobID)
}

func TestSend_ErrorCodes(t *testing.T) {
	tests := []struct {
		name   string
		code   string
		status int
		target error
		retry  bool
	}{
		{"too long", "20", 200, ErrMessageTooLong, false},
		{"bad credentials", "30", 200, ErrInvalidCredentials, false},
		{"undefined header 40", "40", 200, ErrInvalidHeader, false},
		{"undefined header 41", "41", 406, ErrInvalidHeader, false},
		{"iys 50", "50", 200, ErrIYSFilter, false},
		{"iys 51", "51", 200, ErrIYSFilter, false},
		{"bad params", "70", 200, ErrInvalidParams, false},
		{"duplicate", "85", 200, ErrDuplicateLimit, false},
		{"system", "100", 200, ErrSystem, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = io.WriteString(w, `{"code":"`+tt.code+`"}`)
			})
			_, err := c.Send(context.Background(), SMS{To: []string{"5301112233"}, Text: "x"})

			require.Error(t, err)
			assert.ErrorIs(t, err, tt.target)

			var apiErr *Error
			require.ErrorAs(t, err, &apiErr)
			assert.Equal(t, tt.code, apiErr.Code)
			assert.Equal(t, tt.retry, apiErr.Retryable)
		})
	}
}

func TestSend_UnexpectedStatus(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = io.WriteString(w, "boom")
	})
	_, err := c.Send(context.Background(), SMS{To: []string{"5301112233"}, Text: "x"})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "500")
}

func TestSend_Validation(t *testing.T) {
	c := New(Config{UserCode: "u", Password: "p", Header: "H"})

	_, err := c.Send(context.Background(), SMS{Text: "x"})
	assert.ErrorIs(t, err, ErrNoRecipients)

	_, err = c.Send(context.Background(), SMS{To: []string{"5301112233"}})
	assert.ErrorIs(t, err, ErrEmptyMessage)
}

func TestWithEncoding(t *testing.T) {
	var gotBody sendRequest
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		_ = json.Unmarshal(body, &gotBody)
		_, _ = io.WriteString(w, `{"code":"00","jobid":"1"}`)
	}))
	defer srv.Close()

	c := New(Config{Header: "H"}, WithBaseURL(srv.URL), WithHTTPClient(srv.Client()), WithEncoding("ASCII"))
	_, err := c.Send(context.Background(), SMS{To: []string{"5301112233"}, Text: "x"})

	require.NoError(t, err)
	assert.Equal(t, "ASCII", gotBody.Encoding)
}

func TestSend_ContextCancelled(t *testing.T) {
	c := testClient(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"code":"00","jobid":"1"}`)
	})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := c.Send(ctx, SMS{To: []string{"5301112233"}, Text: "x"})
	assert.True(t, errors.Is(err, context.Canceled))
}
