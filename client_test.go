package openlane

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"gotest.tools/v3/assert"
	is "gotest.tools/v3/assert/cmp"
)

func TestNewErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte(`<html>internal-host</html>`))
	}))
	t.Cleanup(srv.Close)

	standard, err := New(WithBaseURL(srv.URL))
	assert.NilError(t, err)

	_, err = standard.GetControlByID(context.Background(), "control-id")
	assert.Check(t, is.ErrorContains(err, "internal-host"))

	safe, err := New(WithBaseURL(srv.URL), WithInterceptors(WithSafeErrorsInterceptor()))
	assert.NilError(t, err)

	_, err = safe.GetControlByID(context.Background(), "control-id")
	assert.Check(t, is.Error(err, "unable to process request (status 502 Bad Gateway)"))
}
