package llm

import "context"

// DisabledClient is used when LLM_ENABLED is false.
type DisabledClient struct{}

// Complete always returns ErrDisabled.
func (DisabledClient) Complete(context.Context, Request) (Response, error) {
	return Response{}, ErrDisabled
}
