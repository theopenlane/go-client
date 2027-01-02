package openlane

import (
	"cmp"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/gqlgo/gqlgenc/clientv2"
	"github.com/pkg/errors"
	"github.com/samber/lo"
	"github.com/theopenlane/utils/rout"
	"github.com/vektah/gqlparser/v2/gqlerror"
)

var (
	// ErrFailedToGetOauthToken is returned when the client fails to get an OAuth2 token
	ErrFailedToGetOauthToken = errors.New("failed to get oauth2 token")
	// ErrNoCookieJarSet is returned when the client does not have a cookie jar, cannot set cookies
	ErrNoCookieJarSet = errors.New("client does not have a cookie jar, cannot set cookies")
	// ErrEmptyCSRFToken is returned when an empty CSRF token is received from the server
	ErrEmptyCSRFToken = errors.New("empty csrf token received from server, cannot continue")
	// ErrCSRFCookieNotFound is returned when the CSRF cookie is not found in the cookie jar
	ErrCSRFCookieNotFound = errors.New("csrf cookie not found in cookie jar, cannot continue")
	// ErrInvalidResponse is returned when a REST response cannot be read, or a GraphQL one with WithSafeErrorsInterceptor
	ErrInvalidResponse = errors.New("the response from the server could not be read")
)

// clientv2BodyPrefix is what clientv2 puts before the response body in an HTTPError message
const clientv2BodyPrefix = "Response body "

// ResponseError is returned by WithSafeErrorsInterceptor when the server answers with an error
// its text is the API's error messages, or only the status when there are none, never the response body
type ResponseError struct {
	// Response is the original error, which can hold the whole response body
	Response *clientv2.ErrorResponse
	// cause is the error Response was found in, including anything wrapped around it
	cause error
}

// Error returns the ResponseError in string format
func (e *ResponseError) Error() string {
	message := strings.Join(lo.FilterMap(lo.FromPtr(e.Response.GqlErrors), gqlErrorMessage), "; ")

	// NetworkError is only set for an error status
	if e.Response.NetworkError == nil {
		return cmp.Or(message, "the server returned an error without a message")
	}

	return failureText(e.Response.NetworkError.Code, cmp.Or(message, replyMessage(e.Response.NetworkError)))
}

// Unwrap returns the original error, so errors.As still finds the clientv2.ErrorResponse
func (e *ResponseError) Unwrap() error {
	return e.cause
}

// gqlErrorMessage returns the message of a GraphQL error, and false for a null entry or one without a message
func gqlErrorMessage(e *gqlerror.Error, _ int) (string, bool) {
	if e == nil {
		return "", false
	}

	return e.Message, e.Message != ""
}

// replyMessage returns the error from a REST style reply, which the API sends for failures before GraphQL runs, such as authentication
func replyMessage(httpErr *clientv2.HTTPError) string {
	var reply rout.Reply
	if err := json.Unmarshal([]byte(strings.TrimPrefix(httpErr.Message, clientv2BodyPrefix)), &reply); err != nil {
		return ""
	}

	return reply.Error
}

// failureText is the text of every REST and GraphQL error status, the API's message or only the status when there is none
func failureText(statusCode int, message string) string {
	if message != "" {
		return message
	}

	status := strings.TrimSpace(fmt.Sprintf("%d %s", statusCode, http.StatusText(statusCode)))

	return fmt.Sprintf("unable to process request (status %s)", status)
}

// invalidResponseError reads as ErrInvalidResponse and keeps the cause, whose text can hold the response body, for errors.Is and errors.As
type invalidResponseError struct {
	cause error
}

func (e *invalidResponseError) Error() string {
	return ErrInvalidResponse.Error()
}

func (e *invalidResponseError) Unwrap() []error {
	return []error{ErrInvalidResponse, e.cause}
}

// AuthenticationError is returned when a user cannot be authenticated
type AuthenticationError struct {
	// StatusCode is the http response code that was returned
	StatusCode int
	// Body of the response
	Body string
}

// Error returns the AuthenticationError in string format
func (e *AuthenticationError) Error() string {
	return failureText(e.StatusCode, e.Body)
}

// newAuthenticationError returns an error when authentication fails
func newAuthenticationError(statusCode int, body string) error {
	return &AuthenticationError{
		StatusCode: statusCode,
		Body:       body,
	}
}

// RequestError is a generic error when a request with the client fails
type RequestError struct {
	// StatusCode is the http response code that was returned
	StatusCode int
	// Body of the response
	Body string
}

// Error returns the RequestError in string format
func (e *RequestError) Error() string {
	return failureText(e.StatusCode, e.Body)
}

// newRequestError returns an error when a client request fails
func newRequestError(statusCode int, body string) error {
	return &RequestError{
		StatusCode: statusCode,
		Body:       body,
	}
}
