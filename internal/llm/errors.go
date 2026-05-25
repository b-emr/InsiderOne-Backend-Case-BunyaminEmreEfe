package llm

import "errors"

// ErrDisabled is returned when LLM_ENABLED is false.
var ErrDisabled = errors.New("LLM feature is disabled")

// ErrProviderNotImplemented is returned when the provider is not wired yet.
var ErrProviderNotImplemented = errors.New("LLM provider is not implemented yet")
