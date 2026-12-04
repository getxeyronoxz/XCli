package provider

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/getxeyronoxz/xcli/internal/config"
	"github.com/getxeyronoxz/xcli/internal/llm/models"
	toolsPkg "github.com/getxeyronoxz/xcli/internal/llm/tools"
	"github.com/getxeyronoxz/xcli/internal/logging"
	"github.com/getxeyronoxz/xcli/internal/message"
)

const (
	anthropicDefaultBaseURL = "https://api.anthropic.com"
	anthropicAPIVersion     = "2023-06-01"
)

type anthropicOptions struct {
	disableCache bool
	shouldThink  func(userMessage string) bool
	baseURL      string
}

type AnthropicOption func(*anthropicOptions)

type anthropicClient struct {
	providerOptions providerClientOptions
	options         anthropicOptions
	client          *http.Client
}

type AnthropicClient ProviderClient

func newAnthropicClient(opts providerClientOptions) AnthropicClient {
	baseURL := anthropicBaseURLFromEnv()
	if baseURL == "" {
		baseURL = anthropicDefaultBaseURL
	}
	anthropicOpts := anthropicOptions{
		baseURL: baseURL,
	}
	for _, o := range opts.anthropicOptions {
		o(&anthropicOpts)
	}
	if anthropicOpts.baseURL == "" {
		anthropicOpts.baseURL = anthropicDefaultBaseURL
	}

	return &anthropicClient{
		providerOptions: opts,
		options:         anthropicOpts,
		client:          &http.Client{Timeout: 10 * time.Minute},
	}
}

// --- wire types -----------------------------------------------------------

type anthropicCacheControl struct {
	Type string `json:"type"`
}

type anthropicImageSource struct {
	Type      string `json:"type"`
	MediaType string `json:"media_type"`
	Data      string `json:"data"`
}

// anthropicContentBlock is a content block of a message. Only the fields
// relevant for the block type are sent.
type anthropicContentBlock struct {
	Type         string                 `json:"type"`
	Text         string                 `json:"text,omitempty"`
	CacheControl *anthropicCacheControl `json:"cache_control,omitempty"`
	Source       *anthropicImageSource  `json:"source,omitempty"`
	ID           string                 `json:"id,omitempty"`
	Name         string                 `json:"name,omitempty"`
	Input        json.RawMessage        `json:"input,omitempty"`
	ToolUseID    string                 `json:"tool_use_id,omitempty"`
	Content      string                 `json:"content,omitempty"`
	IsError      bool                   `json:"is_error,omitempty"`
	Thinking     string                 `json:"thinking,omitempty"`
	Signature    string                 `json:"signature,omitempty"`
}

type anthropicMessage struct {
	Role    string                  `json:"role"`
	Content []anthropicContentBlock `json:"content"`
}

type anthropicTextBlock struct {
	Type         string                 `json:"type"`
	Text         string                 `json:"text"`
	CacheControl *anthropicCacheControl `json:"cache_control,omitempty"`
}

type anthropicToolInputSchema struct {
	Type       string         `json:"type"`
	Properties map[string]any `json:"properties,omitempty"`
	Required   []string       `json:"required,omitempty"`
}

type anthropicTool struct {
	Name         string                   `json:"name"`
	Description  string                   `json:"description,omitempty"`
	InputSchema  anthropicToolInputSchema `json:"input_schema"`
	CacheControl *anthropicCacheControl   `json:"cache_control,omitempty"`
}

type anthropicThinkingConfig struct {
	Type         string `json:"type"`
	BudgetTokens int64  `json:"budget_tokens,omitempty"`
}

type anthropicRequest struct {
	Model     string                   `json:"model"`
	MaxTokens int64                    `json:"max_tokens"`
	System    []anthropicTextBlock     `json:"system,omitempty"`
	Messages  []anthropicMessage       `json:"messages"`
	Tools     []anthropicTool          `json:"tools,omitempty"`
	Thinking  *anthropicThinkingConfig `json:"thinking,omitempty"`
	Stream    bool                     `json:"stream,omitempty"`
}

type anthropicUsage struct {
	InputTokens              int64 `json:"input_tokens"`
	OutputTokens             int64 `json:"output_tokens"`
	CacheCreationInputTokens int64 `json:"cache_creation_input_tokens"`
	CacheReadInputTokens     int64 `json:"cache_read_input_tokens"`
}

type anthropicResponse struct {
	ID         string                  `json:"id"`
	Model      string                  `json:"model"`
	Role       string                  `json:"role"`
	Content    []anthropicContentBlock `json:"content"`
	StopReason string                  `json:"stop_reason"`
	Usage      anthropicUsage          `json:"usage"`
}

type anthropicDelta struct {
	Type        string `json:"type"`
	Text        string `json:"text,omitempty"`
	Thinking    string `json:"thinking,omitempty"`
	PartialJSON string `json:"partial_json,omitempty"`
	Signature   string `json:"signature,omitempty"`
	StopReason  string `json:"stop_reason,omitempty"`
}

type anthropicStreamEvent struct {
	Type         string                 `json:"type"`
	Index        int                    `json:"index"`
	ContentBlock *anthropicContentBlock `json:"content_block,omitempty"`
	Delta        *anthropicDelta        `json:"delta,omitempty"`
	Usage        *anthropicUsage        `json:"usage,omitempty"`
	StopReason   string                 `json:"stop_reason,omitempty"`
	Error        *anthropicErrorBody    `json:"error,omitempty"`
}

type anthropicErrorBody struct {
	Type    string `json:"type"`
	Message string `json:"message"`
}

// anthropicAPIError carries the HTTP status of a failed request.
type anthropicAPIError struct {
	StatusCode int
	Type       string
	Message    string
}

func (e *anthropicAPIError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("anthropic api error (%d): %s", e.StatusCode, e.Message)
	}
	return fmt.Sprintf("anthropic api error (%d)", e.StatusCode)
}

// --- request building -----------------------------------------------------

func (a *anthropicClient) convertMessages(messages []message.Message) []anthropicMessage {
	var anthropicMessages []anthropicMessage
	for i, msg := range messages {
		cache := i > len(messages)-3
		switch msg.Role {
		case message.User:
			content := anthropicContentBlock{Type: "text", Text: msg.Content().String()}
			if cache && !a.options.disableCache {
				content.CacheControl = &anthropicCacheControl{Type: "ephemeral"}
			}
			contentBlocks := []anthropicContentBlock{content}
			for _, binaryContent := range msg.BinaryContent() {
				contentBlocks = append(contentBlocks, anthropicContentBlock{
					Type: "image",
					Source: &anthropicImageSource{
						Type:      "base64",
						MediaType: binaryContent.MIMEType,
						Data:      binaryContent.String(models.ProviderAnthropic),
					},
				})
			}
			anthropicMessages = append(anthropicMessages, anthropicMessage{
				Role:    "user",
				Content: contentBlocks,
			})

		case message.Assistant:
			var blocks []anthropicContentBlock
			if msg.Content().String() != "" {
				content := anthropicContentBlock{Type: "text", Text: msg.Content().String()}
				if cache && !a.options.disableCache {
					content.CacheControl = &anthropicCacheControl{Type: "ephemeral"}
				}
				blocks = append(blocks, content)
			}

			for _, toolCall := range msg.ToolCalls() {
				var inputMap map[string]any
				if err := json.Unmarshal([]byte(toolCall.Input), &inputMap); err != nil {
					continue
				}
				input, err := json.Marshal(inputMap)
				if err != nil {
					continue
				}
				blocks = append(blocks, anthropicContentBlock{
					Type:  "tool_use",
					ID:    toolCall.ID,
					Name:  toolCall.Name,
					Input: input,
				})
			}

			if len(blocks) == 0 {
				logging.Warn("There is a message without content, investigate, this should not happen")
				continue
			}
			anthropicMessages = append(anthropicMessages, anthropicMessage{
				Role:    "assistant",
				Content: blocks,
			})

		case message.Tool:
			results := make([]anthropicContentBlock, 0, len(msg.ToolResults()))
			for _, toolResult := range msg.ToolResults() {
				results = append(results, anthropicContentBlock{
					Type:      "tool_result",
					ToolUseID: toolResult.ToolCallID,
					Content:   toolResult.Content,
					IsError:   toolResult.IsError,
				})
			}
			anthropicMessages = append(anthropicMessages, anthropicMessage{
				Role:    "user",
				Content: results,
			})
		}
	}
	return anthropicMessages
}

func (a *anthropicClient) convertTools(tools []toolsPkg.BaseTool) []anthropicTool {
	anthropicTools := make([]anthropicTool, 0, len(tools))

	for i, tool := range tools {
		info := tool.Info()
		toolParam := anthropicTool{
			Name:        info.Name,
			Description: info.Description,
			InputSchema: anthropicToolInputSchema{
				Type:       "object",
				Properties: info.Parameters,
				Required:   info.Required,
			},
		}

		if i == len(tools)-1 && !a.options.disableCache {
			toolParam.CacheControl = &anthropicCacheControl{Type: "ephemeral"}
		}

		anthropicTools = append(anthropicTools, toolParam)
	}

	return anthropicTools
}

func (a *anthropicClient) finishReason(reason string) message.FinishReason {
	switch reason {
	case "end_turn":
		return message.FinishReasonEndTurn
	case "max_tokens":
		return message.FinishReasonMaxTokens
	case "tool_use":
		return message.FinishReasonToolUse
	case "stop_sequence":
		return message.FinishReasonEndTurn
	default:
		return message.FinishReasonUnknown
	}
}

func (a *anthropicClient) preparedMessages(messages []anthropicMessage, tools []anthropicTool) anthropicRequest {
	var thinking *anthropicThinkingConfig
	if len(messages) > 0 {
		lastMessage := messages[len(messages)-1]
		if lastMessage.Role == "user" {
			messageContent := ""
			for _, block := range lastMessage.Content {
				if block.Type == "text" && block.Text != "" {
					messageContent = block.Text
				}
			}
			if messageContent != "" && a.options.shouldThink != nil && a.options.shouldThink(messageContent) {
				// Anthropic requires a thinking budget of at least 1024 tokens
				// that stays below max_tokens, so thinking is only enabled when
				// the configured output budget allows it.
				if budget := a.thinkingBudget(); budget > 0 {
					thinking = &anthropicThinkingConfig{
						Type:         "enabled",
						BudgetTokens: budget,
					}
				}
			}
		}
	}

	return anthropicRequest{
		Model:     a.providerOptions.model.APIModel,
		MaxTokens: a.providerOptions.maxTokens,
		Messages:  messages,
		Tools:     tools,
		Thinking:  thinking,
		System: []anthropicTextBlock{
			{
				Type: "text",
				Text: a.providerOptions.systemMessage,
				CacheControl: &anthropicCacheControl{
					Type: "ephemeral",
				},
			},
		},
	}
}

// thinkingBudget returns a safe thinking budget for the current request, or 0
// when the output budget is too small to enable extended thinking.
func (a *anthropicClient) thinkingBudget() int64 {
	const minThinkingBudget int64 = 1024

	maxTokens := a.providerOptions.maxTokens
	if maxTokens <= minThinkingBudget {
		return 0
	}
	budget := int64(float64(maxTokens) * 0.8)
	if budget < minThinkingBudget {
		budget = minThinkingBudget
	}
	if budget >= maxTokens {
		budget = maxTokens - 1
	}
	return budget
}

// --- transport ------------------------------------------------------------

func (a *anthropicClient) endpoint(path string) string {
	return strings.TrimSuffix(a.options.baseURL, "/") + path
}

func (a *anthropicClient) newRequest(ctx context.Context, body anthropicRequest) (*http.Request, error) {
	payload, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("failed to encode request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.endpoint("/v1/messages"), bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("anthropic-version", anthropicAPIVersion)
	if a.providerOptions.apiKey != "" {
		req.Header.Set("x-api-key", a.providerOptions.apiKey)
	}
	return req, nil
}

func (a *anthropicClient) do(ctx context.Context, body anthropicRequest) (*http.Response, error) {
	req, err := a.newRequest(ctx, body)
	if err != nil {
		return nil, err
	}
	resp, err := a.client.Do(req)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		defer resp.Body.Close()
		data, _ := io.ReadAll(resp.Body)
		apiErr := &anthropicAPIError{StatusCode: resp.StatusCode}
		var payload struct {
			Error *anthropicErrorBody `json:"error"`
		}
		if json.Unmarshal(data, &payload) == nil && payload.Error != nil {
			apiErr.Type = payload.Error.Type
			apiErr.Message = payload.Error.Message
		} else if len(data) > 0 {
			apiErr.Message = strings.TrimSpace(string(data))
		}
		return nil, apiErr
	}
	return resp, nil
}

func (a *anthropicClient) send(ctx context.Context, messages []message.Message, tools []toolsPkg.BaseTool) (*ProviderResponse, error) {
	preparedMessages := a.preparedMessages(a.convertMessages(messages), a.convertTools(tools))
	cfg := config.Get()
	if cfg != nil && cfg.Debug {
		jsonData, _ := json.Marshal(preparedMessages)
		logging.Debug("Prepared messages", "messages", string(jsonData))
	}

	attempts := 0
	for {
		attempts++
		resp, err := a.do(ctx, preparedMessages)
		if err != nil {
			logging.Error("Error in Anthropic API call", "error", err)
			retry, after, retryErr := a.shouldRetry(attempts, err)
			if retryErr != nil {
				return nil, retryErr
			}
			if retry {
				logging.WarnPersist(fmt.Sprintf("Retrying due to rate limit... attempt %d of %d", attempts, maxRetries), logging.PersistTimeArg, time.Millisecond*time.Duration(after+100))
				select {
				case <-ctx.Done():
					return nil, ctx.Err()
				case <-time.After(time.Duration(after) * time.Millisecond):
					continue
				}
			}
			return nil, retryErr
		}
		defer resp.Body.Close()

		var parsed anthropicResponse
		if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
			return nil, fmt.Errorf("failed to decode response: %w", err)
		}

		content := ""
		for _, block := range parsed.Content {
			if block.Type == "text" {
				content += block.Text
			}
		}

		return &ProviderResponse{
			Content:   content,
			ToolCalls: a.toolCalls(parsed),
			Usage:     a.usage(parsed),
		}, nil
	}
}

func (a *anthropicClient) stream(ctx context.Context, messages []message.Message, tools []toolsPkg.BaseTool) <-chan ProviderEvent {
	preparedMessages := a.preparedMessages(a.convertMessages(messages), a.convertTools(tools))
	preparedMessages.Stream = true
	cfg := config.Get()

	var sessionId string
	requestSeqId := (len(messages) + 1) / 2
	if cfg != nil && cfg.Debug {
		if sid, ok := ctx.Value(toolsPkg.SessionIDContextKey).(string); ok {
			sessionId = sid
		}
		jsonData, _ := json.Marshal(preparedMessages)
		if sessionId != "" {
			filepath := logging.WriteRequestMessageJson(sessionId, requestSeqId, preparedMessages)
			logging.Debug("Prepared messages", "filepath", filepath)
		} else {
			logging.Debug("Prepared messages", "messages", string(jsonData))
		}
	}

	attempts := 0
	eventChan := make(chan ProviderEvent)
	go func() {
		for {
			attempts++
			resp, err := a.do(ctx, preparedMessages)
			if err != nil {
				retry, after, retryErr := a.shouldRetry(attempts, err)
				if retryErr != nil {
					eventChan <- ProviderEvent{Type: EventError, Error: retryErr}
					close(eventChan)
					return
				}
				if retry {
					logging.WarnPersist(fmt.Sprintf("Retrying due to rate limit... attempt %d of %d", attempts, maxRetries), logging.PersistTimeArg, time.Millisecond*time.Duration(after+100))
					select {
					case <-ctx.Done():
						eventChan <- ProviderEvent{Type: EventError, Error: ctx.Err()}
						close(eventChan)
						return
					case <-time.After(time.Duration(after) * time.Millisecond):
						continue
					}
				}
				if ctx.Err() != nil {
					eventChan <- ProviderEvent{Type: EventError, Error: ctx.Err()}
				} else {
					eventChan <- ProviderEvent{Type: EventError, Error: err}
				}
				close(eventChan)
				return
			}

			a.consumeStream(resp, eventChan)

			if ctx.Err() != nil {
				eventChan <- ProviderEvent{Type: EventError, Error: ctx.Err()}
			}
			close(eventChan)
			return
		}
	}()
	return eventChan
}

// consumeStream reads the server sent events of a streaming response and
// translates them into provider events.
func (a *anthropicClient) consumeStream(resp *http.Response, eventChan chan<- ProviderEvent) {
	defer resp.Body.Close()

	var (
		content       strings.Builder
		toolCalls     []message.ToolCall
		currentToolID string
		currentTool   *message.ToolCall
		usage         anthropicUsage
		stopReason    string
	)

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 8*1024*1024)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || !strings.HasPrefix(line, "data:") {
			continue
		}
		payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if payload == "" || payload == "[DONE]" {
			continue
		}

		var event anthropicStreamEvent
		if err := json.Unmarshal([]byte(payload), &event); err != nil {
			logging.Warn("Failed to decode stream event", "error", err)
			continue
		}

		switch event.Type {
		case "content_block_start":
			if event.ContentBlock == nil {
				continue
			}
			if event.ContentBlock.Type == "text" {
				eventChan <- ProviderEvent{Type: EventContentStart}
			} else if event.ContentBlock.Type == "tool_use" {
				currentToolID = event.ContentBlock.ID
				currentTool = &message.ToolCall{
					ID:       event.ContentBlock.ID,
					Name:     event.ContentBlock.Name,
					Input:    "{}",
					Type:     "tool_use",
					Finished: false,
				}
				toolCalls = append(toolCalls, *currentTool)
				eventChan <- ProviderEvent{
					Type:     EventToolUseStart,
					ToolCall: currentTool,
				}
			}
		case "content_block_delta":
			if event.Delta == nil {
				continue
			}
			switch event.Delta.Type {
			case "thinking_delta":
				if event.Delta.Thinking != "" {
					eventChan <- ProviderEvent{
						Type:     EventThinkingDelta,
						Thinking: event.Delta.Thinking,
					}
				}
			case "text_delta":
				if event.Delta.Text != "" {
					content.WriteString(event.Delta.Text)
					eventChan <- ProviderEvent{
						Type:    EventContentDelta,
						Content: event.Delta.Text,
					}
				}
			case "input_json_delta":
				if currentToolID != "" {
					if currentTool != nil {
						currentTool.Input += event.Delta.PartialJSON
					}
					eventChan <- ProviderEvent{
						Type: EventToolUseDelta,
						ToolCall: &message.ToolCall{
							ID:       currentToolID,
							Finished: false,
							Input:    event.Delta.PartialJSON,
						},
					}
				}
			}
		case "content_block_stop":
			if currentToolID != "" {
				if currentTool != nil {
					currentTool.Finished = true
					for i := range toolCalls {
						if toolCalls[i].ID == currentToolID {
							toolCalls[i] = *currentTool
							break
						}
					}
				}
				eventChan <- ProviderEvent{
					Type: EventToolUseStop,
					ToolCall: &message.ToolCall{
						ID: currentToolID,
					},
				}
				currentToolID = ""
				currentTool = nil
			} else {
				eventChan <- ProviderEvent{Type: EventContentStop}
			}
		case "message_delta":
			if event.Usage != nil {
				usage = *event.Usage
			}
			if event.Delta != nil && event.Delta.StopReason != "" {
				stopReason = event.Delta.StopReason
			}
		case "message_stop":
			if stopReason == "" {
				stopReason = event.StopReason
			}
			finishReason := a.finishReason(stopReason)
			if len(toolCalls) > 0 {
				finishReason = message.FinishReasonToolUse
			}
			eventChan <- ProviderEvent{
				Type: EventComplete,
				Response: &ProviderResponse{
					Content:      content.String(),
					ToolCalls:    toolCalls,
					Usage:        a.usageFrom(usage),
					FinishReason: finishReason,
				},
			}
		case "error":
			if event.Error != nil {
				eventChan <- ProviderEvent{
					Type: EventError,
					Error: &anthropicAPIError{
						StatusCode: resp.StatusCode,
						Type:       event.Error.Type,
						Message:    event.Error.Message,
					},
				}
			}
		}
	}

	if err := scanner.Err(); err != nil {
		eventChan <- ProviderEvent{Type: EventError, Error: err}
	}
}

func (a *anthropicClient) shouldRetry(attempts int, err error) (bool, int64, error) {
	var apiErr *anthropicAPIError
	if !errors.As(err, &apiErr) {
		return false, 0, err
	}

	if apiErr.StatusCode != 429 && apiErr.StatusCode != 529 {
		return false, 0, err
	}

	if attempts > maxRetries {
		return false, 0, fmt.Errorf("maximum retry attempts reached for rate limit: %d retries", maxRetries)
	}

	retryMs := 2000 * (1 << (attempts - 1))
	jitterMs := int(float64(retryMs) * 0.2)
	retryMs = retryMs + jitterMs
	return true, int64(retryMs), nil
}

func (a *anthropicClient) toolCalls(msg anthropicResponse) []message.ToolCall {
	var toolCalls []message.ToolCall

	for _, block := range msg.Content {
		if block.Type != "tool_use" {
			continue
		}
		input := "{}"
		if len(block.Input) > 0 {
			input = string(block.Input)
		}
		toolCalls = append(toolCalls, message.ToolCall{
			ID:       block.ID,
			Name:     block.Name,
			Input:    input,
			Type:     "tool_use",
			Finished: true,
		})
	}

	return toolCalls
}

func (a *anthropicClient) usage(msg anthropicResponse) TokenUsage {
	return a.usageFrom(msg.Usage)
}

func (a *anthropicClient) usageFrom(usage anthropicUsage) TokenUsage {
	return TokenUsage{
		InputTokens:         usage.InputTokens,
		OutputTokens:        usage.OutputTokens,
		CacheCreationTokens: usage.CacheCreationInputTokens,
		CacheReadTokens:     usage.CacheReadInputTokens,
	}
}

func WithAnthropicDisableCache() AnthropicOption {
	return func(options *anthropicOptions) {
		options.disableCache = true
	}
}

func WithAnthropicShouldThinkFn(fn func(string) bool) AnthropicOption {
	return func(options *anthropicOptions) {
		options.shouldThink = fn
	}
}

// WithAnthropicBaseURL points the client at a different endpoint, for example
// a proxy or a local test server.
func WithAnthropicBaseURL(baseURL string) AnthropicOption {
	return func(options *anthropicOptions) {
		options.baseURL = baseURL
	}
}

// anthropicBaseURLFromEnv returns a custom endpoint configured through the
// environment, if any.
func anthropicBaseURLFromEnv() string {
	return strings.TrimSpace(os.Getenv("ANTHROPIC_BASE_URL"))
}
