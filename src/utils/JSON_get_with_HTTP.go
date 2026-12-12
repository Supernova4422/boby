// Package utils has no test file, therefore it's ignored code cover calculation.
// This is useful because utils should only contain untestable functions.
package utils

import (
	"fmt"
	"io"
	"net/http"
)

// JSONGetWithHTTP retrieves a JSON from a URL.
func JSONGetWithHTTP(url string) (out io.ReadCloser, err error) {
	resp, err := httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		_ = resp.Body.Close()
		return nil, fmt.Errorf("unexpected HTTP status %d for %s", resp.StatusCode, url)
	}
	return resp.Body, nil
}
