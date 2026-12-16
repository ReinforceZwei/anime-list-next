package source

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"
)

const maxAttempts = 3

// DoRetry performs reqFn up to three times. Network errors, 429, and 5xx are
// retried with backoff. Other status codes, including 404, are returned as-is
// so callers can tell "not published" from a transport failure. The request
// must be safe to repeat (no body, or a body the factory rebuilds).
func DoRetry(ctx context.Context, client *http.Client, reqFn func() (*http.Request, error), sleep Sleeper) (*http.Response, error) {
	if client == nil {
		client = http.DefaultClient
	}
	if sleep == nil {
		sleep = DefaultSleep
	}
	backoffs := []time.Duration{0, time.Second, 3 * time.Second}
	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if err := sleep(ctx, backoffs[attempt]); err != nil {
			return nil, err
		}
		req, err := reqFn()
		if err != nil {
			return nil, err
		}
		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
			_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
			resp.Body.Close()
			lastErr = fmt.Errorf("http %d", resp.StatusCode)
			continue
		}
		return resp, nil
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("request failed")
	}
	return nil, lastErr
}
