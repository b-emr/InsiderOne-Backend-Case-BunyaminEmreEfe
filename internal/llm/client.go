package llm

import "context"

// Client completes natural-language requests using a configured LLM provider.
type Client interface {
	Complete(ctx context.Context, req Request) (Response, error)
}
