package openlane

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gqlgo/gqlgenc/clientv2"
	"gotest.tools/v3/assert"
	is "gotest.tools/v3/assert/cmp"
)

const testQuery = "query Test { __typename }"

func newTestClient(t *testing.T, status int, body string) *clientv2.Client {
	t.Helper()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)

	return clientv2.NewClient(srv.Client(), srv.URL, nil, WithSafeErrorsInterceptor())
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
		{name: "error page", status: http.StatusBadGateway, body: `<html>internal-host</html>`, want: "unable to process request (status 502 Bad Gateway)"},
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

func TestWithSafeErrorsInterceptorKeepsCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var data map[string]any

	err := newTestClient(t, http.StatusOK, `{"data":{}}`).Post(ctx, "Test", testQuery, &data, nil)
	assert.Check(t, is.ErrorIs(err, context.Canceled))
}

func TestWithSafeErrorsInterceptorSuccess(t *testing.T) {
	var data map[string]any

	err := newTestClient(t, http.StatusOK, `{"data":{"__typename":"Query"}}`).Post(context.Background(), "Test", testQuery, &data, nil)
	assert.NilError(t, err)
	assert.Check(t, is.Equal(data["__typename"], "Query"))
}
