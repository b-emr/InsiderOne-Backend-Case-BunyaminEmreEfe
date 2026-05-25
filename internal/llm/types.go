package llm

// Request is a provider-agnostic completion input.
type Request struct {
	BuiltPrompt BuiltPrompt
}

// Response is a provider-agnostic completion output.
type Response struct {
	Answer string
	Model  string
}
