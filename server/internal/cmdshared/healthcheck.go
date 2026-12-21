package cmdshared

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"
)

const healthcheckProbeTimeout = 2 * time.Second

var errHealthcheckNotReady = errors.New("healthcheck probe returned non-2xx status")

func RunHealthcheck(port int) error {
	url := fmt.Sprintf("http://127.0.0.1:%d/readyz", port)

	ctx, cancel := context.WithTimeout(context.Background(), healthcheckProbeTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("build healthcheck request: %w", err)
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("healthcheck probe %s: %w", url, err)
	}

	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("%w: %s status %d", errHealthcheckNotReady, url, resp.StatusCode)
	}

	return nil
}
