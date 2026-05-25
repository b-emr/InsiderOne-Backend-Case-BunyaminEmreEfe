package llm

import "errors"

// ErrDisabled is returned when LLM_ENABLED is false.
var ErrDisabled = errors.New("LLM feature is disabled")

// ErrProviderNotImplemented is returned when the provider is not wired yet.
var ErrProviderNotImplemented = errors.New("LLM provider is not implemented yet")

// ErrMissingAPIKey is returned when the provider client has no API key configured.
var ErrMissingAPIKey = errors.New("LLM API key is not configured")

// ErrProviderHTTP is returned when the provider responds with a non-success HTTP status.
var ErrProviderHTTP = errors.New("LLM provider request failed")

// ErrMalformedResponse is returned when the provider response cannot be parsed.
var ErrMalformedResponse = errors.New("LLM provider returned an invalid response")

// ErrTimeout is returned when the provider request exceeds the configured timeout.
var ErrTimeout = errors.New("LLM request timed out")

// ErrEmptyAnswer is returned when the provider returns no text content.
var ErrEmptyAnswer = errors.New("LLM returned an empty answer")
