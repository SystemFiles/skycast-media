// Package upstream performs HTTP calls whose errors omit the request URL.
package upstream

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

const maxBody = 8 << 20

// DoJSON performs one request. Errors name the path and status, not the URL,
// so a query-string credential cannot leak.
func DoJSON(ctx context.Context, client *http.Client, method, rawURL string, headers map[string]string, body []byte) ([]byte, error) {
	var r io.Reader
	if body != nil {
		r = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, rawURL, r)
	if err != nil {
		return nil, errors.New("bad request url")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			return nil, errors.New(ue.Err.Error())
		}
		return nil, errors.New("request failed")
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxBody))
	if err != nil {
		return nil, errors.New("read response")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("%s %s: %d", method, req.URL.Path, resp.StatusCode)
	}
	return b, nil
}
