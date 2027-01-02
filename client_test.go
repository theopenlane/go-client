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

var errInterceptor = errors.New("token refresh failed")

func failingInterceptor(context.Context, *http.Request, *clientv2.GQLRequestInfo, any, clientv2.RequestInterceptorFunc) error {
	return errInterceptor
}

func TestNewErrors(t *testing.T) {
	const page = `<html>internal-host</html>`

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(page))
	}))
	t.Cleanup(srv.Close)

	safe, err := New(WithBaseURL(srv.URL))
	assert.NilError(t, err)

	_, err = safe.GetControlByID(context.Background(), "control-id")
	assert.Check(t, is.Error(err, "unable to process request (status 502 Bad Gateway)"))

	raw, err := New(WithBaseURL(srv.URL), WithRawErrors())
	assert.NilError(t, err)

	_, err = raw.GetControlByID(context.Background(), "control-id")
	assert.Check(t, is.ErrorContains(err, "internal-host"))

	failing, err := New(WithBaseURL(srv.URL), WithInterceptors(failingInterceptor))
	assert.NilError(t, err)

	_, err = failing.GetControlByID(context.Background(), "control-id")
	assert.Check(t, is.Error(err, errInterceptor.Error()))
}
