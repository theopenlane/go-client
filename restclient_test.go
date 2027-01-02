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

func newTestRestClient(t *testing.T, status int, contentType, body string, opts ...ClientOption) RestClient {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set(httpsling.HeaderContentType, contentType)
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)

	c, err := NewRestClient(NewDefaultConfig(), append(opts, WithBaseURL(srv.URL))...)
	assert.NilError(t, err)

	return c
}

func TestRestClientErrorStatus(t *testing.T) {
	cases := []struct {
		name        string
		status      int
		contentType string
		body        string
		wantBody    string
		wantText    string
	}{
		{name: "api error", status: http.StatusBadRequest, contentType: httpsling.ContentTypeJSON, body: `{"success":false,"error":"Invalid token"}`, wantBody: "Invalid token", wantText: "Invalid token"},
		{name: "html error page", status: http.StatusBadGateway, contentType: "text/html", body: `<html>internal-host</html>`, wantText: "unable to process request (status 502 Bad Gateway)"},
		{name: "malformed json", status: http.StatusBadGateway, contentType: httpsling.ContentTypeJSON, body: `{"error":`, wantText: "unable to process request (status 502 Bad Gateway)"},
		{name: "empty body", status: http.StatusServiceUnavailable, contentType: httpsling.ContentTypeJSON, wantText: "unable to process request (status 503 Service Unavailable)"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := newTestRestClient(t, tc.status, tc.contentType, tc.body)

			_, err := c.Login(context.Background(), &api.LoginRequest{})
			assert.Check(t, is.Error(err, tc.wantText))

			var authErr *AuthenticationError
			assert.Assert(t, errors.As(err, &authErr))
			assert.Check(t, is.DeepEqual(AuthenticationError{StatusCode: tc.status, Body: tc.wantBody}, *authErr))

			_, err = c.VerifyEmail(context.Background(), &api.VerifyRequest{Token: "token"})
			assert.Check(t, is.Error(err, tc.wantText))

			var requestErr *RequestError
			assert.Assert(t, errors.As(err, &requestErr))
			assert.Check(t, is.DeepEqual(RequestError{StatusCode: tc.status, Body: tc.wantBody}, *requestErr))
		})
	}
}

func TestRestClientSuccess(t *testing.T) {
	c := newTestRestClient(t, http.StatusOK, httpsling.ContentTypeJSON, `{"success":true}`)

	out, err := c.Login(context.Background(), &api.LoginRequest{})
	assert.NilError(t, err)
	assert.Check(t, out.Success)
}

func TestRestClientInvalidResponse(t *testing.T) {
	_, err := newTestRestClient(t, http.StatusOK, "text/html", `<html></html>`).Login(context.Background(), &api.LoginRequest{})
	assert.Check(t, is.ErrorIs(err, ErrInvalidResponse))
	assert.Check(t, is.Error(err, ErrInvalidResponse.Error()))

	_, err = newTestRestClient(t, http.StatusOK, "text/html", `<html></html>`, WithRawErrors()).Login(context.Background(), &api.LoginRequest{})
	assert.Check(t, is.ErrorIs(err, httpsling.ErrUnsupportedContentType))
	assert.Check(t, !errors.Is(err, ErrInvalidResponse))
}

func TestRestClientKeepsCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := newTestRestClient(t, http.StatusOK, httpsling.ContentTypeJSON, `{"success":true}`).Login(ctx, &api.LoginRequest{})
	assert.Check(t, is.ErrorIs(err, context.Canceled))
	assert.Check(t, !errors.Is(err, ErrInvalidResponse))
}
