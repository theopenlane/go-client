package openlane

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/theopenlane/httpsling"
	"gotest.tools/v3/assert"
	is "gotest.tools/v3/assert/cmp"

	api "github.com/theopenlane/core/common/openapi"
)

func newTestRestClient(t *testing.T, status int, headers map[string]string, body string) RestClient {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		for name, value := range headers {
			w.Header().Set(name, value)
		}

		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)

	c, err := NewRestClient(NewDefaultConfig(), WithBaseURL(srv.URL))
	assert.NilError(t, err)

	return c
}

func contentType(value string) map[string]string {
	return map[string]string{httpsling.HeaderContentType: value}
}

func TestRestClientErrorStatus(t *testing.T) {
	cases := []struct {
		name     string
		status   int
		headers  map[string]string
		body     string
		wantBody string
		wantText string
	}{
		{name: "api error", status: http.StatusBadRequest, headers: contentType(httpsling.ContentTypeJSON), body: `{"success":false,"error":"Invalid token"}`, wantBody: "Invalid token", wantText: "Invalid token"},
		{name: "html error page", status: http.StatusBadGateway, headers: contentType("text/html"), body: `<html>internal-host</html>`, wantText: "unable to process request (status 502 Bad Gateway)"},
		{name: "plain text", status: http.StatusBadGateway, headers: contentType(httpsling.ContentTypeText), body: `internal-host`, wantText: "unable to process request (status 502 Bad Gateway)"},
		{name: "malformed json", status: http.StatusBadGateway, headers: contentType(httpsling.ContentTypeJSON), body: `{"error":`, wantText: "unable to process request (status 502 Bad Gateway)"},
		{name: "empty body", status: http.StatusServiceUnavailable, headers: contentType(httpsling.ContentTypeJSON), wantText: "unable to process request (status 503 Service Unavailable)"},
		{name: "connection dropped mid body", status: http.StatusBadGateway, headers: map[string]string{httpsling.HeaderContentLength: "100"}, body: `{"error":`, wantText: "unable to process request (status 502 Bad Gateway)"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := newTestRestClient(t, tc.status, tc.headers, tc.body)

			_, err := c.Login(context.Background(), &api.LoginRequest{})
			assert.Check(t, is.Error(err, tc.wantText))

			var authErr *AuthenticationError
			if assert.Check(t, errors.As(err, &authErr)) {
				assert.Check(t, is.DeepEqual(AuthenticationError{StatusCode: tc.status, Body: tc.wantBody}, *authErr))
			}

			_, err = c.VerifyEmail(context.Background(), &api.VerifyRequest{Token: "token"})
			assert.Check(t, is.Error(err, tc.wantText))

			var requestErr *RequestError
			if assert.Check(t, errors.As(err, &requestErr)) {
				assert.Check(t, is.DeepEqual(RequestError{StatusCode: tc.status, Body: tc.wantBody}, *requestErr))
			}
		})
	}
}

func TestRestClientSuccess(t *testing.T) {
	c := newTestRestClient(t, http.StatusOK, contentType(httpsling.ContentTypeJSON), `{"success":true}`)

	out, err := c.Login(context.Background(), &api.LoginRequest{})
	assert.NilError(t, err)
	assert.Check(t, out.Success)
}

func TestRestClientInvalidResponse(t *testing.T) {
	for _, mediaType := range []string{"text/html", httpsling.ContentTypeText, httpsling.ContentTypeJSON} {
		t.Run(mediaType, func(t *testing.T) {
			_, err := newTestRestClient(t, http.StatusOK, contentType(mediaType), `<html></html>`).Login(context.Background(), &api.LoginRequest{})
			assert.Check(t, is.ErrorIs(err, ErrInvalidResponse))
			assert.Check(t, is.Error(err, ErrInvalidResponse.Error()))
		})
	}
}

func TestRestClientKeepsCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := newTestRestClient(t, http.StatusOK, contentType(httpsling.ContentTypeJSON), `{"success":true}`).Login(ctx, &api.LoginRequest{})
	assert.Check(t, is.ErrorIs(err, context.Canceled))
	assert.Check(t, !errors.Is(err, ErrInvalidResponse))
}
