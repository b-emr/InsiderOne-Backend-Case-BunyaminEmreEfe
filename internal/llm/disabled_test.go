package llm

import (
	"context"
	"errors"
	"testing"
)

func TestDisabledClient_ReturnsErrDisabled(t *testing.T) {
	var client Client = DisabledClient{}
	_, err := client.Complete(context.Background(), Request{})
	if !errors.Is(err, ErrDisabled) {
		t.Fatalf("err = %v, want ErrDisabled", err)
	}
}
