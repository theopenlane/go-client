package openlane

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gqlgo/gqlgenc/clientv2"
	"gotest.tools/v3/assert"
	is "gotest.tools/v3/assert/cmp"
)

const testQuery = "query Test { __typename }"

var errInterceptor = errors.New("token refresh failed")

func failingInterceptor(context.Context, *http.Request, *clientv2.GQLRequestInfo, any, clientv2.RequestInterceptorFunc) error {
	return errInterceptor
}

func wrappingInterceptor(ctx context.Context, req *http.Request, gqlInfo *clientv2.GQLRequestInfo, res any, next clientv2.RequestInterceptorFunc) error {
	return fmt.Errorf("%w: %w", errInterceptor, next(ctx, req, gqlInfo, res))
}

func newTestClient(t *testing.T, status int, body string, interceptors ...clientv2.RequestInterceptor) *clientv2.Client {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)

	return clientv2.NewClient(srv.Client(), srv.URL, nil, append(interceptors, WithSafeErrorsInterceptor())...)
}

func TestWithSafeErrorsInterceptorResponseErrors(t *testing.T) {
	cases := []struct {
		name   string
		status int
		body   string
		want   string
	}{
		{name: "graphql errors", status: http.StatusOK, body: `{"errors":[{"message":"boom"},{"message":"bang"}],"data":null}`, want: "boom; bang"},
		{name: "graphql errors with an error status", status: http.StatusInternalServerError, body: `{"errors":[{"message":"database unavailable"}]}`, want: "database unavailable"},
		{name: "null and empty graphql errors are skipped", status: http.StatusOK, body: `{"errors":[null,{"extensions":{"code":"X"}},{"message":"boom"}]}`, want: "boom"},
		{name: "graphql error without a message", status: http.StatusOK, body: `{"errors":[{"extensions":{"code":"X"}}]}`, want: "the server returned an error without a message"},
		{name: "graphql error without a message and an error status", status: http.StatusInternalServerError, body: `{"errors":[null]}`, want: "unable to process request (status 500 Internal Server Error)"},
		{name: "rest style reply", status: http.StatusUnauthorized, body: `{"success":false,"error":"token expired"}`, want: "token expired"},
		{name: "error page", status: http.StatusBadGateway, body: `<html>internal-host</html>`, want: "unable to process request (status 502 Bad Gateway)"},
		{name: "unknown status", status: 520, body: `<html>internal-host</html>`, want: "unable to process request (status 520)"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var data map[string]any

			err := newTestClient(t, tc.status, tc.body).Post(context.Background(), "Test", testQuery, &data, nil)
			assert.Check(t, is.Error(err, tc.want))

			var original *clientv2.ErrorResponse
			assert.Check(t, errors.As(err, &original))
		})
	}
}

func TestWithSafeErrorsInterceptorInvalidResponse(t *testing.T) {
	var data map[string]any

	err := newTestClient(t, http.StatusOK, `<html>internal-host</html>`).Post(context.Background(), "Test", testQuery, &data, nil)
	assert.Check(t, is.ErrorIs(err, ErrInvalidResponse))
	assert.Check(t, is.Error(err, ErrInvalidResponse.Error()))
}

func TestWithSafeErrorsInterceptorKeepsInterceptorErrors(t *testing.T) {
	var data map[string]any

	err := newTestClient(t, http.StatusOK, `{"data":{}}`, failingInterceptor).Post(context.Background(), "Test", testQuery, &data, nil)
	assert.Check(t, is.Error(err, errInterceptor.Error()))

	err = newTestClient(t, http.StatusBadGateway, `<html>internal-host</html>`).Post(context.Background(), "Test", testQuery, &data, nil, wrappingInterceptor)
	assert.Check(t, is.ErrorIs(err, errInterceptor))
	assert.Check(t, is.Error(err, "unable to process request (status 502 Bad Gateway)"))
}

func TestWithSafeErrorsInterceptorKeepsCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var data map[string]any

	err := newTestClient(t, http.StatusOK, `{"data":{}}`).Post(ctx, "Test", testQuery, &data, nil)
	assert.Check(t, is.ErrorIs(err, context.Canceled))
	assert.Check(t, !errors.Is(err, ErrInvalidResponse))
}

func TestWithSafeErrorsInterceptorSuccess(t *testing.T) {
	var data map[string]any

	err := newTestClient(t, http.StatusOK, `{"data":{"__typename":"Query"}}`).Post(context.Background(), "Test", testQuery, &data, nil)
	assert.NilError(t, err)
	assert.Check(t, is.Equal(data["__typename"], "Query"))
}
