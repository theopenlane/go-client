package openlane

import (
	"net/url"
	"slices"

	"github.com/gqlgo/gqlgenc/clientv2"
)

// Config is the configuration for the API client
type Config struct {
	// BaseURL is the base URL for the API
	BaseURL *url.URL `json:"baseUrl" yaml:"base_url" default:"https://api.theopenlane.io"`
	// GraphQLPath is the path to the GraphQL endpoint
	GraphQLPath string `json:"graphqlPath" default:"/query"`
	// Interceptors are the request interceptors for the graph client
	Interceptors []clientv2.RequestInterceptor
	// Credentials are the credentials for the client
	Credentials Credentials
	// Clientv2Options are the options for the graph client
	Clientv2Options clientv2.Options
	// RawErrors returns graph client errors and REST decode errors as is, and their text can hold the whole response body
	RawErrors bool
}

// graphInterceptors returns the graph client interceptors, with safe errors last so errors from the others keep their text
func (c *Config) graphInterceptors() []clientv2.RequestInterceptor {
	if c.RawErrors {
		return c.Interceptors
	}

	return append(slices.Clone(c.Interceptors), WithSafeErrorsInterceptor())
}

// GraphRequestPath returns the full URL path for the GraphQL endpoint
func GraphRequestPath(config *Config) string {
	baseurl := config.BaseURL.String()

	return baseurl + config.GraphQLPath
}

const (
	localDevHost = "localhost:17608"
	host         = "api.theopenlane.io"
	defaultPath  = "/query"
	historyPath  = "/history/query"
)

// NewDefaultConfig returns a new default configuration for the API client
// and connecting to the production environment
func NewDefaultConfig() Config {
	c := defaultConfig

	c.BaseURL = &url.URL{
		Scheme: "https",
		Host:   host,
	}

	return c
}

// NewLocalConfig returns a new default configuration for the API client
// for local development
func NewLocalConfig() Config {
	c := defaultConfig

	c.BaseURL = &url.URL{
		Scheme: "http",
		Host:   localDevHost,
	}

	return c
}

var defaultConfig = Config{
	BaseURL:         &url.URL{},
	GraphQLPath:     defaultPath,
	Clientv2Options: clientv2.Options{ParseDataAlongWithErrors: true},
}
