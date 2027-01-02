package openlane

import (
	"context"
	"encoding/json"

	"github.com/theopenlane/httpsling"
	"github.com/theopenlane/utils/rout"

	api "github.com/theopenlane/core/common/openapi"
)

// IntegrationProvidersResponse is the response listing available integration definitions
type IntegrationProvidersResponse struct {
	rout.Reply
	// Providers is the list of available integration provider definitions
	Providers json.RawMessage `json:"providers"`
}

// ListIntegrationProviders returns declarative metadata about available third-party integration definitions
func (s *APIv1) ListIntegrationProviders(ctx context.Context) (out *IntegrationProvidersResponse, err error) {
	return receive[IntegrationProvidersResponse](ctx, s, newRequestError,
		httpsling.Get(v1Path("integrations/providers")))
}

// ConfigureIntegration stores non-OAuth credentials for a provider definition
func (s *APIv1) ConfigureIntegration(ctx context.Context, in *api.ConfigureIntegrationRequest) (out *api.ConfigureIntegrationResponse, err error) {
	return receive[api.ConfigureIntegrationResponse](ctx, s, newRequestError,
		httpsling.Post(v1Path("integrations/"+in.DefinitionID+"/config")),
		httpsling.Body(in))
}

// DisconnectIntegration executes the definition-driven teardown flow for an installed integration
func (s *APIv1) DisconnectIntegration(ctx context.Context, in *api.DisconnectIntegrationRequest) (out *api.DeleteIntegrationResponse, err error) {
	return receive[api.DeleteIntegrationResponse](ctx, s, newRequestError,
		httpsling.Post(v1Path("integrations/"+in.IntegrationID+"/disconnect")))
}

// RunIntegrationOperation executes or queues a provider operation against an installed integration
func (s *APIv1) RunIntegrationOperation(ctx context.Context, in *api.RunIntegrationOperationRequest) (out *api.RunIntegrationOperationResponse, err error) {
	return receive[api.RunIntegrationOperationResponse](ctx, s, newRequestError,
		httpsling.Post(v1Path("integrations/"+in.IntegrationID+"/operations/run")),
		httpsling.Body(in.Body))
}
