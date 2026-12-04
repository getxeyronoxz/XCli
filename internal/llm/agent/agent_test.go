package agent

import (
	"context"
	"testing"

	"github.com/getxeyronoxz/xcli/internal/llm/models"
	"github.com/getxeyronoxz/xcli/internal/llm/provider"
	"github.com/getxeyronoxz/xcli/internal/llm/tools"
	"github.com/getxeyronoxz/xcli/internal/message"
	"github.com/getxeyronoxz/xcli/internal/pubsub"
	"github.com/getxeyronoxz/xcli/internal/session"
)

// --- fakes -----------------------------------------------------------------

type fakeSessionService struct {
	*pubsub.Broker[session.Session]
	sess session.Session
}

func newFakeSessionService() *fakeSessionService {
	return &fakeSessionService{
		Broker: pubsub.NewBroker[session.Session](),
		sess:   session.Session{ID: "session-1", Title: "t"},
	}
}

func (f *fakeSessionService) Create(ctx context.Context, title string) (session.Session, error) {
	return f.sess, nil
}
func (f *fakeSessionService) CreateTitleSession(ctx context.Context, parent string) (session.Session, error) {
	return f.sess, nil
}
func (f *fakeSessionService) CreateTaskSession(ctx context.Context, toolCallID, parent, title string) (session.Session, error) {
	return f.sess, nil
}
func (f *fakeSessionService) Get(ctx context.Context, id string) (session.Session, error) {
	return f.sess, nil
}
func (f *fakeSessionService) List(ctx context.Context) ([]session.Session, error) {
	return []session.Session{f.sess}, nil
}
func (f *fakeSessionService) Save(ctx context.Context, s session.Session) (session.Session, error) {
	f.sess = s
	return s, nil
}
func (f *fakeSessionService) Delete(ctx context.Context, id string) error { return nil }

type fakeMessageService struct {
	*pubsub.Broker[message.Message]
	messages []message.Message
	nextID   int
}

func newFakeMessageService() *fakeMessageService {
	return &fakeMessageService{Broker: pubsub.NewBroker[message.Message]()}
}

func (f *fakeMessageService) Create(ctx context.Context, sessionID string, params message.CreateMessageParams) (message.Message, error) {
	f.nextID++
	m := message.Message{
		ID:        "msg-" + string(rune('0'+f.nextID)),
		SessionID: sessionID,
		Role:      params.Role,
		Parts:     params.Parts,
		Model:     params.Model,
	}
	f.messages = append(f.messages, m)
	return m, nil
}
func (f *fakeMessageService) Update(ctx context.Context, m message.Message) error {
	for i := range f.messages {
		if f.messages[i].ID == m.ID {
			f.messages[i] = m
			return nil
		}
	}
	return nil
}
func (f *fakeMessageService) Get(ctx context.Context, id string) (message.Message, error) {
	for _, m := range f.messages {
		if m.ID == id {
			return m, nil
		}
	}
	return message.Message{}, nil
}
func (f *fakeMessageService) List(ctx context.Context, sessionID string) ([]message.Message, error) {
	return f.messages, nil
}
func (f *fakeMessageService) Delete(ctx context.Context, id string) error { return nil }
func (f *fakeMessageService) DeleteSessionMessages(ctx context.Context, sessionID string) error {
	return nil
}

// scriptedProvider replays a fixed list of provider events.
type scriptedProvider struct {
	events []provider.ProviderEvent
	tool   models.Model
}

func (p *scriptedProvider) SendMessages(ctx context.Context, msgs []message.Message, ts []tools.BaseTool) (*provider.ProviderResponse, error) {
	return nil, nil
}

func (p *scriptedProvider) StreamResponse(ctx context.Context, msgs []message.Message, ts []tools.BaseTool) <-chan provider.ProviderEvent {
	ch := make(chan provider.ProviderEvent, len(p.events))
	for _, ev := range p.events {
		ch <- ev
	}
	close(ch)
	return ch
}

func (p *scriptedProvider) Model() models.Model { return p.tool }

// echoTool records that it ran.
type echoTool struct {
	ran bool
}

func (e *echoTool) Info() tools.ToolInfo {
	return tools.ToolInfo{
		Name:     "echo",
		Required: []string{"text"},
		Parameters: map[string]any{
			"text": map[string]any{"type": "string"},
		},
	}
}

func (e *echoTool) Run(ctx context.Context, call tools.ToolCall) (tools.ToolResponse, error) {
	e.ran = true
	return tools.NewTextResponse("echoed"), nil
}

// --- tests -----------------------------------------------------------------

// The Anthropic provider emits EventToolUseStart/Stop but only carries the
// tool calls on EventComplete. The agent must keep them and run the tool.
func TestAgentRunsToolFromAnthropicStyleEvents(t *testing.T) {
	tool := &echoTool{}
	sessions := newFakeSessionService()
	messages := newFakeMessageService()

	prov := &scriptedProvider{
		tool: models.Model{ID: "anthropic.test", Provider: models.ProviderAnthropic, APIModel: "claude-test"},
		events: []provider.ProviderEvent{
			{
				Type:     provider.EventToolUseStart,
				ToolCall: &message.ToolCall{ID: "toolu_1", Name: "echo"},
			},
			{
				Type:     provider.EventToolUseDelta,
				ToolCall: &message.ToolCall{ID: "toolu_1", Input: `{"text":"hi"}`},
			},
			{
				Type:     provider.EventToolUseStop,
				ToolCall: &message.ToolCall{ID: "toolu_1"},
			},
			{
				Type: provider.EventComplete,
				Response: &provider.ProviderResponse{
					Content:   "calling a tool",
					ToolCalls: []message.ToolCall{{ID: "toolu_1", Name: "echo", Input: `{"text":"hi"}`, Finished: true}},
				},
			},
		},
	}

	a := &agent{
		Broker:   pubsub.NewBroker[AgentEvent](),
		sessions: sessions,
		messages: messages,
		tools:    []tools.BaseTool{tool},
		provider: prov,
	}

	assistantMsg, toolResults, err := a.streamAndHandleEvents(context.Background(), "session-1", []message.Message{
		{Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: "echo hi"}}},
	})
	if err != nil {
		t.Fatalf("streamAndHandleEvents: %v", err)
	}

	if !tool.ran {
		t.Fatal("tool was never executed")
	}
	if len(assistantMsg.ToolCalls()) != 1 {
		t.Fatalf("assistant tool calls = %d, want 1", len(assistantMsg.ToolCalls()))
	}
	if toolResults == nil {
		t.Fatal("expected tool results")
	}
	if len(toolResults.ToolResults()) != 1 {
		t.Fatalf("tool results = %d, want 1", len(toolResults.ToolResults()))
	}
}

// Thinking text must reach the assistant message. The provider puts it in
// ProviderEvent.Thinking.
func TestAgentCapturesThinkingFromProviderEvent(t *testing.T) {
	sessions := newFakeSessionService()
	messages := newFakeMessageService()

	prov := &scriptedProvider{
		tool: models.Model{ID: "anthropic.test", Provider: models.ProviderAnthropic, APIModel: "claude-test"},
		events: []provider.ProviderEvent{
			{Type: provider.EventThinkingDelta, Thinking: "let me think"},
			{Type: provider.EventComplete, Response: &provider.ProviderResponse{Content: "done"}},
		},
	}

	a := &agent{
		Broker:   pubsub.NewBroker[AgentEvent](),
		sessions: sessions,
		messages: messages,
		provider: prov,
	}

	assistantMsg, _, err := a.streamAndHandleEvents(context.Background(), "session-1", []message.Message{
		{Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: "think"}}},
	})
	if err != nil {
		t.Fatalf("streamAndHandleEvents: %v", err)
	}

	found := ""
	for _, part := range assistantMsg.Parts {
		if r, ok := part.(message.ReasoningContent); ok {
			found = r.Thinking
		}
	}
	if found != "let me think" {
		t.Fatalf("captured thinking = %q, want %q", found, "let me think")
	}
}

// A provider that signals a tool call through the event stream but reports no
// tool calls on completion must not lose the call: the agent already knows
// about it.
func TestAgentKeepsToolCallsWhenCompleteReportsNone(t *testing.T) {
	tool := &echoTool{}
	sessions := newFakeSessionService()
	messages := newFakeMessageService()

	prov := &scriptedProvider{
		tool: models.Model{ID: "anthropic.test", Provider: models.ProviderAnthropic, APIModel: "claude-test"},
		events: []provider.ProviderEvent{
			{
				Type:     provider.EventToolUseStart,
				ToolCall: &message.ToolCall{ID: "toolu_1", Name: "echo"},
			},
			{
				Type:     provider.EventToolUseDelta,
				ToolCall: &message.ToolCall{ID: "toolu_1", Input: `{"text":"hi"}`},
			},
			{
				Type:     provider.EventToolUseStop,
				ToolCall: &message.ToolCall{ID: "toolu_1"},
			},
			{
				Type: provider.EventComplete,
				Response: &provider.ProviderResponse{
					Content:   "calling a tool",
					ToolCalls: nil,
				},
			},
		},
	}

	a := &agent{
		Broker:   pubsub.NewBroker[AgentEvent](),
		sessions: sessions,
		messages: messages,
		tools:    []tools.BaseTool{tool},
		provider: prov,
	}

	assistantMsg, _, err := a.streamAndHandleEvents(context.Background(), "session-1", []message.Message{
		{Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: "echo hi"}}},
	})
	if err != nil {
		t.Fatalf("streamAndHandleEvents: %v", err)
	}

	if len(assistantMsg.ToolCalls()) != 1 {
		t.Fatalf("assistant tool calls = %d, want 1 (tool call was wiped)", len(assistantMsg.ToolCalls()))
	}
}

// Tool input arrives in fragments; the agent must accumulate them so the tool
// receives valid JSON arguments.
func TestAgentAccumulatesToolCallInput(t *testing.T) {
	sessions := newFakeSessionService()
	messages := newFakeMessageService()

	prov := &scriptedProvider{
		tool: models.Model{ID: "anthropic.test", Provider: models.ProviderAnthropic, APIModel: "claude-test"},
		events: []provider.ProviderEvent{
			{
				Type:     provider.EventToolUseStart,
				ToolCall: &message.ToolCall{ID: "toolu_1", Name: "echo"},
			},
			{
				Type:     provider.EventToolUseDelta,
				ToolCall: &message.ToolCall{ID: "toolu_1", Input: `{"text":`},
			},
			{
				Type:     provider.EventToolUseDelta,
				ToolCall: &message.ToolCall{ID: "toolu_1", Input: `"hi"}`},
			},
			{
				Type:     provider.EventToolUseStop,
				ToolCall: &message.ToolCall{ID: "toolu_1"},
			},
		},
	}

	a := &agent{
		Broker:   pubsub.NewBroker[AgentEvent](),
		sessions: sessions,
		messages: messages,
		provider: prov,
	}

	assistantMsg, _, err := a.streamAndHandleEvents(context.Background(), "session-1", []message.Message{
		{Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: "echo hi"}}},
	})
	if err != nil {
		t.Fatalf("streamAndHandleEvents: %v", err)
	}

	calls := assistantMsg.ToolCalls()
	if len(calls) != 1 {
		t.Fatalf("tool calls = %d, want 1", len(calls))
	}
	if calls[0].Input != `{"text":"hi"}` {
		t.Fatalf("tool input = %q, want %q", calls[0].Input, `{"text":"hi"}`)
	}
}
