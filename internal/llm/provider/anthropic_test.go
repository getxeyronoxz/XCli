package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/getxeyronoxz/xcli/internal/llm/models"
	"github.com/getxeyronoxz/xcli/internal/llm/tools"
	"github.com/getxeyronoxz/xcli/internal/message"
)

func testAnthropicClient(t *testing.T, server *httptest.Server, opts ...AnthropicOption) *anthropicClient {
	t.Helper()

	model := models.Model{
		ID:               "anthropic.test",
		Name:             "Test",
		Provider:         models.ProviderAnthropic,
		APIModel:         "claude-test",
		ContextWindow:    100000,
		DefaultMaxTokens: 1024,
	}

	anthropicOpts := []AnthropicOption{WithAnthropicBaseURL(server.URL)}
	anthropicOpts = append(anthropicOpts, opts...)

	client := newAnthropicClient(providerClientOptions{
		apiKey:           "test-key",
		model:            model,
		maxTokens:        512,
		systemMessage:    "system prompt",
		anthropicOptions: anthropicOpts,
	})

	return client.(*anthropicClient)
}

func TestAnthropicSendBuildsRequest(t *testing.T) {
	var received map[string]any
	var receivedHeaders http.Header

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedHeaders = r.Header.Clone()
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Errorf("failed to decode request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{
			"id":"msg_1",
			"model":"claude-test",
			"role":"assistant",
			"content":[
				{"type":"text","text":"hello"},
				{"type":"tool_use","id":"toolu_1","name":"bash","input":{"command":"ls"}}
			],
			"stop_reason":"tool_use",
			"usage":{"input_tokens":11,"output_tokens":7,"cache_read_input_tokens":3,"cache_creation_input_tokens":2}
		}`)
	}))
	defer server.Close()

	client := testAnthropicClient(t, server)

	messages := []message.Message{
		{Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: "list files"}}},
	}

	resp, err := client.send(context.Background(), messages, []tools.BaseTool{})
	if err != nil {
		t.Fatalf("send failed: %v", err)
	}

	if resp.Content != "hello" {
		t.Fatalf("content = %q, want %q", resp.Content, "hello")
	}
	if len(resp.ToolCalls) != 1 {
		t.Fatalf("expected 1 tool call, got %d", len(resp.ToolCalls))
	}
	if resp.ToolCalls[0].Name != "bash" || resp.ToolCalls[0].ID != "toolu_1" {
		t.Fatalf("unexpected tool call: %+v", resp.ToolCalls[0])
	}
	if !strings.Contains(resp.ToolCalls[0].Input, "\"command\":\"ls\"") {
		t.Fatalf("unexpected tool input: %s", resp.ToolCalls[0].Input)
	}
	if resp.Usage.InputTokens != 11 || resp.Usage.OutputTokens != 7 {
		t.Fatalf("unexpected usage: %+v", resp.Usage)
	}
	if resp.Usage.CacheReadTokens != 3 || resp.Usage.CacheCreationTokens != 2 {
		t.Fatalf("unexpected cache usage: %+v", resp.Usage)
	}

	if got := receivedHeaders.Get("x-api-key"); got != "test-key" {
		t.Fatalf("x-api-key = %q", got)
	}
	if got := receivedHeaders.Get("anthropic-version"); got != anthropicAPIVersion {
		t.Fatalf("anthropic-version = %q", got)
	}
	if received["model"] != "claude-test" {
		t.Fatalf("model = %v", received["model"])
	}
	if received["max_tokens"] != float64(512) {
		t.Fatalf("max_tokens = %v", received["max_tokens"])
	}
	if _, ok := received["stream"]; ok {
		t.Fatal("stream should not be set for a non streaming request")
	}
}

func TestAnthropicStreamEvents(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)
		events := []string{
			`{"type":"content_block_start","index":0,"content_block":{"type":"text","text":""}}`,
			`{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"Hel"}}`,
			`{"type":"content_block_delta","index":0,"delta":{"type":"text_delta","text":"lo"}}`,
			`{"type":"content_block_stop","index":0}`,
			`{"type":"content_block_start","index":1,"content_block":{"type":"tool_use","id":"toolu_9","name":"bash","input":{}}}`,
			`{"type":"content_block_delta","index":1,"delta":{"type":"input_json_delta","partial_json":"{\"command\":\"ls\"}"}}`,
			`{"type":"content_block_stop","index":1}`,
			`{"type":"message_delta","delta":{"stop_reason":"tool_use"},"usage":{"input_tokens":5,"output_tokens":9}}`,
			`{"type":"message_stop"}`,
		}
		for _, event := range events {
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", "message", event)
			if flusher != nil {
				flusher.Flush()
			}
		}
	}))
	defer server.Close()

	client := testAnthropicClient(t, server)

	messages := []message.Message{
		{Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: "run ls"}}},
	}

	var (
		text       strings.Builder
		sawStart   bool
		sawTool    bool
		sawToolEnd bool
		complete   *ProviderResponse
	)

	for event := range client.stream(context.Background(), messages, []tools.BaseTool{}) {
		switch event.Type {
		case EventContentStart:
			sawStart = true
		case EventContentDelta:
			text.WriteString(event.Content)
		case EventToolUseStart:
			sawTool = true
		case EventToolUseStop:
			sawToolEnd = true
		case EventComplete:
			complete = event.Response
		case EventError:
			t.Fatalf("unexpected error event: %v", event.Error)
		}
	}

	if !sawStart {
		t.Fatal("expected a content start event")
	}
	if text.String() != "Hello" {
		t.Fatalf("streamed text = %q, want %q", text.String(), "Hello")
	}
	if !sawTool || !sawToolEnd {
		t.Fatal("expected tool use start and stop events")
	}
	if complete == nil {
		t.Fatal("expected a complete event")
	}
	if complete.Content != "Hello" {
		t.Fatalf("complete content = %q", complete.Content)
	}
	if complete.FinishReason != message.FinishReasonToolUse {
		t.Fatalf("finish reason = %v", complete.FinishReason)
	}
	if complete.Usage.OutputTokens != 9 {
		t.Fatalf("usage = %+v", complete.Usage)
	}
}

func TestAnthropicStreamCompleteReportsToolCalls(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)
		events := []string{
			`{"type":"content_block_start","index":0,"content_block":{"type":"tool_use","id":"toolu_1","name":"bash","input":{}}}`,
			`{"type":"content_block_delta","index":0,"delta":{"type":"input_json_delta","partial_json":"{\"command\":\"ls\"}"}}`,
			`{"type":"content_block_stop","index":0}`,
			`{"type":"message_delta","delta":{"stop_reason":"tool_use"},"usage":{"input_tokens":5,"output_tokens":9}}`,
			`{"type":"message_stop"}`,
		}
		for _, event := range events {
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", "message", event)
			if flusher != nil {
				flusher.Flush()
			}
		}
	}))
	defer server.Close()

	client := testAnthropicClient(t, server)

	messages := []message.Message{
		{Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: "run ls"}}},
	}

	var complete *ProviderResponse
	for event := range client.stream(context.Background(), messages, []tools.BaseTool{}) {
		if event.Type == EventComplete {
			complete = event.Response
		}
		if event.Type == EventError {
			t.Fatalf("unexpected error event: %v", event.Error)
		}
	}

	if complete == nil {
		t.Fatal("expected a complete event")
	}
	if len(complete.ToolCalls) != 1 {
		t.Fatalf("complete tool calls = %d, want 1: %+v", len(complete.ToolCalls), complete.ToolCalls)
	}
	call := complete.ToolCalls[0]
	if call.ID != "toolu_1" {
		t.Fatalf("tool call id = %q, want %q", call.ID, "toolu_1")
	}
	if call.Name != "bash" {
		t.Fatalf("tool call name = %q, want %q", call.Name, "bash")
	}
	if !strings.Contains(call.Input, "ls") {
		t.Fatalf("tool call input = %q, want it to contain %q", call.Input, "ls")
	}
	if !call.Finished {
		t.Fatal("tool call should be marked finished")
	}
}

func TestAnthropicStreamThinkingDeltaCarriesThinking(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		flusher, _ := w.(http.Flusher)
		events := []string{
			`{"type":"content_block_start","index":0,"content_block":{"type":"thinking","thinking":""}}`,
			`{"type":"content_block_delta","index":0,"delta":{"type":"thinking_delta","thinking":"let me think"}}`,
			`{"type":"content_block_stop","index":0}`,
			`{"type":"message_delta","delta":{"stop_reason":"end_turn"},"usage":{"input_tokens":5,"output_tokens":9}}`,
			`{"type":"message_stop"}`,
		}
		for _, event := range events {
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", "message", event)
			if flusher != nil {
				flusher.Flush()
			}
		}
	}))
	defer server.Close()

	client := testAnthropicClient(t, server)

	messages := []message.Message{
		{Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: "think"}}},
	}

	var thinking strings.Builder
	for event := range client.stream(context.Background(), messages, []tools.BaseTool{}) {
		if event.Type == EventThinkingDelta {
			thinking.WriteString(event.Thinking)
		}
		if event.Type == EventError {
			t.Fatalf("unexpected error event: %v", event.Error)
		}
	}

	if thinking.String() != "let me think" {
		t.Fatalf("thinking = %q, want %q", thinking.String(), "let me think")
	}
}

func TestAnthropicAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"type":"error","error":{"type":"invalid_request_error","message":"bad request"}}`)
	}))
	defer server.Close()

	client := testAnthropicClient(t, server)

	messages := []message.Message{
		{Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: "hi"}}},
	}

	_, err := client.send(context.Background(), messages, []tools.BaseTool{})
	if err == nil {
		t.Fatal("expected an error")
	}

	apiErr, ok := err.(*anthropicAPIError)
	if !ok {
		t.Fatalf("expected anthropicAPIError, got %T", err)
	}
	if apiErr.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d", apiErr.StatusCode)
	}
	if apiErr.Message != "bad request" {
		t.Fatalf("message = %q", apiErr.Message)
	}

	retry, _, retryErr := client.shouldRetry(1, err)
	if retry || retryErr == nil {
		t.Fatalf("expected no retry for a client error, got retry=%v err=%v", retry, retryErr)
	}
}

func TestAnthropicRateLimitIsRetried(t *testing.T) {
	client := testAnthropicClient(t, httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {})))

	err := &anthropicAPIError{StatusCode: http.StatusTooManyRequests, Message: "slow down"}
	retry, _, retryErr := client.shouldRetry(1, err)
	if !retry || retryErr != nil {
		t.Fatalf("expected retry, got retry=%v err=%v", retry, retryErr)
	}

	retry, _, retryErr = client.shouldRetry(maxRetries+1, err)
	if retry || retryErr == nil {
		t.Fatalf("expected no retry after the limit, got retry=%v err=%v", retry, retryErr)
	}
}

func TestAnthropicThinkingConfig(t *testing.T) {
	var received map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&received)
		fmt.Fprint(w, `{"content":[{"type":"text","text":"ok"}]}`)
	}))
	defer server.Close()

	client := testAnthropicClient(t, server, WithAnthropicShouldThinkFn(func(string) bool { return true }))
	client.providerOptions.maxTokens = 4096

	messages := []message.Message{
		{Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: "think about it"}}},
	}

	if _, err := client.send(context.Background(), messages, []tools.BaseTool{}); err != nil {
		t.Fatalf("send failed: %v", err)
	}

	thinking, ok := received["thinking"].(map[string]any)
	if !ok {
		t.Fatalf("thinking config missing: %v", received)
	}
	if thinking["type"] != "enabled" {
		t.Fatalf("thinking type = %v", thinking["type"])
	}
	budget, ok := thinking["budget_tokens"].(float64)
	if !ok || int64(budget) < 1024 {
		t.Fatalf("thinking budget = %v", thinking["budget_tokens"])
	}
	if int64(budget) >= client.providerOptions.maxTokens {
		t.Fatalf("thinking budget %v must stay below max_tokens %d", budget, client.providerOptions.maxTokens)
	}
}

func TestAnthropicThinkingSkippedForSmallBudget(t *testing.T) {
	var received map[string]any
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&received)
		fmt.Fprint(w, `{"content":[{"type":"text","text":"ok"}]}`)
	}))
	defer server.Close()

	client := testAnthropicClient(t, server, WithAnthropicShouldThinkFn(func(string) bool { return true }))
	client.providerOptions.maxTokens = 512

	messages := []message.Message{
		{Role: message.User, Parts: []message.ContentPart{message.TextContent{Text: "think about it"}}},
	}

	if _, err := client.send(context.Background(), messages, []tools.BaseTool{}); err != nil {
		t.Fatalf("send failed: %v", err)
	}

	if _, ok := received["thinking"]; ok {
		t.Fatalf("thinking should be skipped for a small output budget: %v", received)
	}
}
