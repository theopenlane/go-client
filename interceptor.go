package openlane

import (
	"context"
	"errors"
	"net"
	"net/http"

	"github.com/gqlgo/gqlgenc/clientv2"
	"github.com/rs/zerolog/log"
	"github.com/theopenlane/iam/auth"
)

// WithAuthorization adds the authorization header and session to the client request
func (a Authorization) WithAuthorization() clientv2.RequestInterceptor {
	return func(
		ctx context.Context,
		req *http.Request,
		gqlInfo *clientv2.GQLRequestInfo,
		res any,
		next clientv2.RequestInterceptorFunc,
	) error {
		// setting authorization header if its not already set
		a.SetAuthorizationHeader(req)

		// add session cookie
		a.SetSessionCookie(req)

		return next(ctx, req, gqlInfo, res)
	}
}

// WithCSRFTokenInterceptor adds a CSRF token interceptor to the client request
// in the header
func WithCSRFTokenInterceptor(token string) clientv2.RequestInterceptor {
	return func(
		ctx context.Context,
		req *http.Request,
		gqlInfo *clientv2.GQLRequestInfo,
		res any,
		next clientv2.RequestInterceptorFunc,
	) error {
		// set the CSRF token in the request header if it is not empty
		if token != "" {
			req.Header.Set(csrfHeader, token)
		}

		return next(ctx, req, gqlInfo, res)
	}
}

// WithLoggingInterceptor adds a http debug logging interceptor
func WithLoggingInterceptor() clientv2.RequestInterceptor {
	return func(ctx context.Context, req *http.Request, gqlInfo *clientv2.GQLRequestInfo, res any, next clientv2.RequestInterceptorFunc) error {
		log.Info().Interface("request body", req.Body).Msg("request body sent")

		return next(ctx, req, gqlInfo, res)
	}
}

// WithEmptyInterceptor adds an empty interceptor
func WithEmptyInterceptor() clientv2.RequestInterceptor {
	return func(ctx context.Context, req *http.Request, gqlInfo *clientv2.GQLRequestInfo, res any, next clientv2.RequestInterceptorFunc) error {
		return next(ctx, req, gqlInfo, res)
	}
}

// WithSafeErrorsInterceptor keeps response bodies out of error text, so errors can be shown to users
// it is off by default, add it last because it also hides the text of errors from interceptors that run inside it
func WithSafeErrorsInterceptor() clientv2.RequestInterceptor {
	return func(ctx context.Context, req *http.Request, gqlInfo *clientv2.GQLRequestInfo, res any, next clientv2.RequestInterceptorFunc) error {
		return safeError(next(ctx, req, gqlInfo, res))
	}
}

// safeError replaces errors whose text can hold the response body, and returns connection errors unchanged
func safeError(err error) error {
	if err == nil {
		return nil
	}

	if resp, ok := errors.AsType[*clientv2.ErrorResponse](err); ok {
		return &ResponseError{Response: resp, cause: err}
	}

	if isConnectionError(err) {
		return err
	}

	return &invalidResponseError{cause: err}
}

// isConnectionError reports whether the request failed, timed out or was canceled, rather than being answered
func isConnectionError(err error) bool {
	_, ok := errors.AsType[net.Error](err)

	return ok || errors.Is(err, context.Canceled)
}

// WithImpersonationInterceptor adds impersonation headers to the request
func WithImpersonationInterceptor(userID string, orgID string) clientv2.RequestInterceptor {
	return func(ctx context.Context, req *http.Request, gqlInfo *clientv2.GQLRequestInfo, res any, next clientv2.RequestInterceptorFunc) error {
		if userID != "" {
			req.Header.Set(auth.UserIDHeader, userID)
		}

		if orgID != "" {
			req.Header.Set(auth.OrganizationIDHeader, orgID)
		}

		return next(ctx, req, gqlInfo, res)
	}
}

// WithOrganizationHeader adds the organization id header to the request
// this is required when using personal access tokens that are authorized for more than one organization
func WithOrganizationHeader(orgID string) clientv2.RequestInterceptor {
	return func(ctx context.Context, req *http.Request, gqlInfo *clientv2.GQLRequestInfo, res any, next clientv2.RequestInterceptorFunc) error {
		if orgID != "" {
			req.Header.Set(auth.OrganizationIDHeader, orgID)
		}

		return next(ctx, req, gqlInfo, res)
	}
}
