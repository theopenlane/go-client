// Package schema holds the GraphQL schema the client was generated from
package schema

import _ "embed"

// Schema is the GraphQL schema the client was generated from, as SDL
//
//go:embed schema.graphql
var Schema string
