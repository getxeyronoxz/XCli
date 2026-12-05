package agent

import (
	"context"
	"errors"
	"testing"

	"github.com/getxeyronoxz/xcli/internal/pubsub"
)

// Regression: with no provider configured the agent is built with nil
// providers so the TUI can still open. Model() and Run() must degrade to a
// clear error instead of panicking on a nil provider.
func TestAgentWithoutProviderDegrades(t *testing.T) {
	a := &agent{Broker: pubsub.NewBroker[AgentEvent]()}

	if got := a.Model(); got.ID != "" {
		t.Fatalf("Model() with no provider = %q, want zero model", got.ID)
	}

	_, err := a.Run(context.Background(), "session-1", "hello")
	if !errors.Is(err, ErrNoProviderConfigured) {
		t.Fatalf("Run() with no provider error = %v, want ErrNoProviderConfigured", err)
	}
}
