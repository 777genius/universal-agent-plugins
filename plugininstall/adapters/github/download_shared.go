package github

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/777genius/plugin-kit-ai/plugininstall/domain"
	"github.com/777genius/plugin-kit-ai/plugininstall/internal/httpconfig"
)

func (c *Client) downloadClient() *http.Client {
	if c.DLClient == nil {
		c.DLClient = httpconfig.DownloadClient()
	}
	return c.DLClient
}

func (c *Client) downloadMaxBytes() int64 {
	max := c.MaxBytes
	if max <= 0 {
		max = httpconfig.DefaultMaxDownloadBytes
	}
	return max
}

const maxRetryAfter = 30 * time.Second

// Retry-After may be delta-seconds or an HTTP-date. Clamp before duration
// conversion, including positive decimal values too large for uint64.
func retryAfterDelay(value string, now time.Time) time.Duration {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0
	}
	if strings.Trim(value, "0123456789") == "" {
		seconds, err := strconv.ParseUint(value, 10, 64)
		if err != nil || seconds > uint64(maxRetryAfter/time.Second) {
			return maxRetryAfter
		}
		return time.Duration(seconds) * time.Second
	}
	if date, err := http.ParseTime(value); err == nil {
		return max(0, min(maxRetryAfter, date.Sub(now)))
	}
	return 0
}

func waitForRetry(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return domain.NewError(domain.ExitNetwork, ctx.Err().Error())
	case <-timer.C:
		if err := ctx.Err(); err != nil {
			return domain.NewError(domain.ExitNetwork, err.Error())
		}
		return nil
	}
}

func backoff(attempt int) time.Duration {
	d := time.Duration(1<<uint(attempt-1)) * time.Second
	if d > 30*time.Second {
		d = 30 * time.Second
	}
	return d + time.Duration(attempt*100)*time.Millisecond
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
