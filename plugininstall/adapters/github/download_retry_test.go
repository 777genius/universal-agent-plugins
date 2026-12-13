package github

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/777genius/plugin-kit-ai/plugininstall/internal/httpconfig"
)

type retryRoundTripper func(*http.Request) (*http.Response, error)

func (f retryRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func TestRetryAfterDelayBounded(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		value string
		want  time.Duration
	}{
		{"", 0}, {"-1", 0}, {"invalid", 0}, {"0", 0}, {"5", 5 * time.Second},
		{"2147483647", maxRetryAfter}, {"18446744073709551616", maxRetryAfter},
		{now.Add(4 * time.Second).Format(http.TimeFormat), 4 * time.Second},
		{now.Add(time.Hour).Format(http.TimeFormat), maxRetryAfter},
		{now.Add(-time.Second).Format(http.TimeFormat), 0},
	} {
		if got := retryAfterDelay(tc.value, now); got != tc.want {
			t.Fatalf("Retry-After %q: got %v want %v", tc.value, got, tc.want)
		}
	}
}

func TestDownloadRetry429CancellationAndFinalAttempt(t *testing.T) {
	for _, final := range []bool{false, true} {
		ctx, cancel := context.WithCancel(context.Background())
		client := NewClient("")
		calls := 0
		client.DLClient = &http.Client{Transport: retryRoundTripper(func(*http.Request) (*http.Response, error) {
			calls++
			if !final {
				cancel()
			}
			return &http.Response{
				StatusCode: http.StatusTooManyRequests,
				Header:     http.Header{"Retry-After": {"30"}},
				Body:       io.NopCloser(strings.NewReader("rate limited")),
			}, nil
		})}
		attempt := 0
		if final {
			attempt = httpconfig.MaxRetries429
		}
		done := make(chan error, 1)
		go func() {
			_, _, retry, err := client.downloadAttempt(ctx, "https://example.invalid/release", 1024, attempt)
			if retry || err == nil {
				done <- io.ErrUnexpectedEOF
				return
			}
			done <- nil
		}()
		select {
		case err := <-done:
			cancel()
			if err != nil || calls != 1 {
				t.Fatalf("final=%v calls=%d err=%v", final, calls, err)
			}
		case <-time.After(2 * time.Second):
			cancel()
			t.Fatalf("final=%v: 429 blocked instead of terminating", final)
		}
	}
}
