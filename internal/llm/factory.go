package llm

import (
	"context"
	"fmt"
)

// PendingProviderClient is returned when LLM is enabled but the provider adapter is not implemented yet.
type PendingProviderClient struct {
	Provider string
	Model    string
}

// Complete reports that the provider is not available in this build.
func (c PendingProviderClient) Complete(context.Context, Request) (Response, error) {
	return Response{}, fmt.Errorf("%w: %s", ErrProviderNotImplemented, c.Provider)
}
