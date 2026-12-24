package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog"
)

// *http.Client that forces all outbound connections to use IPv4.
//
// This is useful in environments where IPv6 resolution exists (AAAA records are returned)
// but IPv6 egress is unavailable or unreliable (common in some Docker/container setups).
// By dialing with "tcp4" regardless of the requested network, it avoids flaky dual-stack
// behavior and intermittent request failures.
//
// The returned client uses sensible defaults for timeouts/keepalives and enables HTTP/2
// negotiation (over TLS) when supported by the server.
var client = sync.OnceValue(func() *http.Client {
	dialer := &net.Dialer{
		Timeout:   10 * time.Second,
		KeepAlive: 30 * time.Second,
	}
	return &http.Client{
		Transport: &http.Transport{
			DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
				return dialer.DialContext(ctx, "tcp4", addr)
			},
			ForceAttemptHTTP2: true,
		},
		Timeout: 10 * time.Second,
	}
})

// ErrWarning indicates that a non-critical error occurred during a request. Although the error
// prevents the cache from being updated, it is expected under certain transient conditions (for
// example, a 502 Gateway error) that are beyond our control. Such errors warrant only a warning
// rather than a full failure.
var ErrWarning = errors.New("non-critical error encountered during request")

// StatusError is returned by Request for non-2xx responses. It unwraps to ErrWarning so it is
// still treated as non-critical, while letting callers react to specific status codes.
type StatusError struct {
	Code int
}

func (e StatusError) Error() string {
	return fmt.Sprintf("%s: status code %d", ErrWarning, e.Code)
}

func (e StatusError) Unwrap() error {
	return ErrWarning
}

// Request sends an HTTP request using the provided client with a 1-minute timeout and returns
// the response body as a byte slice. It handles common transient network errors—including timeouts,
// unexpected EOFs, and TCP connection resets—by logging warnings and returning a non-critical
// WarningError. Non-2xx HTTP responses are also treated as warnings.
func Request(request *http.Request, logger *zerolog.Logger) ([]byte, error) {
	var (
		url       = request.URL.String()
		reqLogger = logger.With().Str("url", url).Logger()
		start     = time.Now()
		client    = client()
		resp, err = client.Do(request)
	)
	if err != nil {
		if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
			reqLogger.Warn().Msg("connection timed out for")
			return []byte{}, ErrWarning
		}
		if errors.Is(err, context.DeadlineExceeded) {
			reqLogger.Warn().Msg("request timed out for")
			return []byte{}, ErrWarning
		}
		if errors.Is(err, io.ErrUnexpectedEOF) {
			reqLogger.Warn().Msg("unexpected EOF from")
			return []byte{}, ErrWarning
		}
		if strings.Contains(err.Error(), "read: connection reset by peer") {
			reqLogger.Warn().Msg("tcp connection reset by peer from")
			return []byte{}, ErrWarning
		}
		return []byte{}, fmt.Errorf("sending request to %s: %w", url, err)
	}
	defer func() {
		if resp != nil && resp.Body != nil {
			_ = resp.Body.Close()
		}
	}()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		reqLogger.Warn().Int("code", resp.StatusCode).Msg("non-200 status code")
		return []byte{}, StatusError{Code: resp.StatusCode}
	} else if resp.StatusCode == http.StatusNoContent {
		return []byte{}, fmt.Errorf(
			"%d status no content returned when content is expected from %s",
			resp.StatusCode,
			url,
		)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			reqLogger.Warn().Msg("reading body timed out for")
			return []byte{}, ErrWarning
		}
		if errors.Is(err, io.ErrUnexpectedEOF) {
			reqLogger.Warn().Msg("unexpected EOF while reading body from")
			return []byte{}, ErrWarning
		}
		return []byte{}, fmt.Errorf("reading response body for %s: %w", url, err)
	}

	reqLogger.Info().Dur("duration", time.Since(start)).Msg("made request")
	return body, nil
}

// RequestJSON sends an HTTP request using the provided client, reads the response body, and
// unmarshals the JSON into a value of type T. It relies on Request to perform the HTTP call. In
// case of a request failure or JSON parsing error, it logs the relevant details and returns the
// error.
func RequestJSON[T any](
	request *http.Request,
	logger *zerolog.Logger,
) (T, error) {
	var data T

	request.Header.Add("accept", "application/json")
	body, err := Request(request, logger)
	if err != nil {
		return data, err
	}

	err = json.Unmarshal(body, &data)
	if err != nil {
		logger.Debug().Msg(string(body))
		return data, fmt.Errorf("parsing json from %s: %w", request.URL.String(), err)
	}

	return data, nil
}
