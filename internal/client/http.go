package client

import (
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"github.com/getsentry/sentry-go"
)

// NewSentryHTTPClient returns an *http.Client whose transport creates a Sentry
// child span for every outgoing request. The span records:
//   - http.duration_ms - round-trip duration in milliseconds
//   - http.query.keys - sorted, comma-joined query parameter names (never values)
//   - http.request.method, server.address, server.port
//   - http.response.status_code, http.response_content_length
//
// Sentry-Trace and baggage headers are propagated to the downstream service.
func NewSentryHTTPClient(transport *http.RoundTripper) *http.Client {
	if transport == nil {
		transport = &http.DefaultTransport
	}
	return &http.Client{
		Transport: &sentryRoundTripper{
			wrapped: *transport,
		},
	}
}

type sentryRoundTripper struct {
	wrapped http.RoundTripper
}

func (t *sentryRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	parentSpan := sentry.SpanFromContext(req.Context())
	if parentSpan == nil {
		// No active transaction — still propagate trace context if a hub exists.
		if hub := sentry.GetHubFromContext(req.Context()); hub != nil {
			req.Header.Add(sentry.SentryBaggageHeader, hub.GetBaggage())
			req.Header.Add(sentry.SentryTraceHeader, hub.GetTraceparent())
		}
		return t.wrapped.RoundTrip(req)
	}

	// Strip the query: values may carry user data. Only the keys are recorded.
	stripped := *req.URL
	stripped.RawQuery = ""
	stripped.Fragment = ""
	cleanURL := stripped.Redacted()
	span := parentSpan.StartChild(
		"http.client",
		sentry.WithDescription(fmt.Sprintf("%s %s", req.Method, cleanURL)),
	)
	defer span.Finish()

	span.SetData("http.request.method", req.Method)
	span.SetData("server.address", req.URL.Hostname())
	span.SetData("server.port", req.URL.Port())

	if keys := queryKeys(req.URL.Query()); keys != "" {
		span.SetData("http.query.keys", keys)
	}

	req.Header.Add(sentry.SentryBaggageHeader, span.ToBaggage())
	req.Header.Add(sentry.SentryTraceHeader, span.ToSentryTrace())

	start := time.Now()
	span.SetData("http.duration_ms", time.Since(start).Milliseconds())

	resp, err := t.wrapped.RoundTrip(req)
	if err != nil {
		span.Status = sentry.SpanStatusInternalError
		return resp, err
	}

	if resp != nil {
		span.Status = sentry.HTTPtoSpanStatus(resp.StatusCode)
		span.SetData("http.response.status_code", resp.StatusCode)
		span.SetData("http.response_content_length", resp.ContentLength)
	}

	return resp, err
}

// SentryHeaders returns an http.Header populated with Sentry trace-propagation
// headers from the current hub. Used for protocols (e.g. WebSocket) that bypass
// the HTTP transport layer.
func SentryHeaders() http.Header {
	h := http.Header{}
	if hub := sentry.CurrentHub(); hub != nil {
		h.Add(sentry.SentryTraceHeader, hub.GetTraceparent())
		h.Add(sentry.SentryBaggageHeader, hub.GetBaggage())
	}
	return h
}

func queryKeys(q url.Values) string {
	keys := make([]string, 0, len(q))
	for k := range q {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return strings.Join(keys, ",")
}
