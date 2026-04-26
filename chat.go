package deepseek

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
)

const (
	// ModelDeepSeekV4Flash identifies the DeepSeek V4 Flash model.
	ModelDeepSeekV4Flash = "deepseek-v4-flash"
	// ModelDeepSeekV4Pro identifies the DeepSeek V4 Pro model.
	ModelDeepSeekV4Pro = "deepseek-v4-pro"
)

const (
	// MessageRoleSystem identifies a system message.
	MessageRoleSystem MessageRole = "system"
	// MessageRoleUser identifies a user message.
	MessageRoleUser MessageRole = "user"
	// MessageRoleAssistant identifies an assistant message.
	MessageRoleAssistant MessageRole = "assistant"
	// MessageRoleTool identifies a tool message.
	MessageRoleTool MessageRole = "tool"
)

const (
	// ThinkingTypeEnabled enables DeepSeek thinking mode.
	ThinkingTypeEnabled ThinkingType = "enabled"
	// ThinkingTypeDisabled disables DeepSeek thinking mode.
	ThinkingTypeDisabled ThinkingType = "disabled"
)

const (
	// ReasoningEffortHigh requests high reasoning effort.
	ReasoningEffortHigh ReasoningEffort = "high"
	// ReasoningEffortMax requests maximum reasoning effort.
	ReasoningEffortMax ReasoningEffort = "max"
)

const (
	// ResponseFormatText requests regular text output.
	ResponseFormatText ResponseFormatType = "text"
	// ResponseFormatJSONObject requests JSON object output.
	ResponseFormatJSONObject ResponseFormatType = "json_object"
)

const (
	// ToolTypeFunction identifies a function tool.
	ToolTypeFunction ToolType = "function"
)

const (
	// ToolChoiceModeNone prevents tool calls.
	ToolChoiceModeNone ToolChoiceMode = "none"
	// ToolChoiceModeAuto lets the model decide whether to call tools.
	ToolChoiceModeAuto ToolChoiceMode = "auto"
	// ToolChoiceModeRequired forces the model to call one or more tools.
	ToolChoiceModeRequired ToolChoiceMode = "required"
)

const (
	// FinishReasonStop indicates normal completion.
	FinishReasonStop FinishReason = "stop"
	// FinishReasonLength indicates the model hit a length limit.
	FinishReasonLength FinishReason = "length"
	// FinishReasonContentFilter indicates content filtering truncated the output.
	FinishReasonContentFilter FinishReason = "content_filter"
	// FinishReasonToolCalls indicates the model requested tool calls.
	FinishReasonToolCalls FinishReason = "tool_calls"
	// FinishReasonInsufficientSystemResource indicates the request was interrupted by backend resource limits.
	FinishReasonInsufficientSystemResource FinishReason = "insufficient_system_resource"
)

// MessageRole identifies the role attached to a chat message.
type MessageRole string

// ThinkingType controls whether DeepSeek reasoning mode is enabled.
type ThinkingType string

// ReasoningEffort controls the amount of reasoning DeepSeek should apply.
type ReasoningEffort string

// ResponseFormatType identifies the requested output format.
type ResponseFormatType string

// ToolType identifies a supported tool type.
type ToolType string

// ToolChoiceMode controls how the model chooses tools.
type ToolChoiceMode string

// FinishReason describes why a chat response stopped.
type FinishReason string

// Message represents a DeepSeek chat message.
type Message struct {
	Role             MessageRole `json:"role"`
	Content          *string     `json:"content"`
	Name             string      `json:"name,omitempty"`
	Prefix           bool        `json:"prefix,omitempty"`
	ReasoningContent *string     `json:"reasoning_content,omitempty"`
	ToolCalls        []ToolCall  `json:"tool_calls,omitempty"`
	ToolCallID       string      `json:"tool_call_id,omitempty"`
}

// Thinking configures DeepSeek thinking mode.
type Thinking struct {
	Type ThinkingType `json:"type,omitempty"`
}

// ResponseFormat configures the expected chat response format.
type ResponseFormat struct {
	Type ResponseFormatType `json:"type,omitempty"`
}

// StreamOptions configures optional streaming behavior.
type StreamOptions struct {
	IncludeUsage bool `json:"include_usage,omitempty"`
}

// Tool describes a tool the model may call.
type Tool struct {
	Type     ToolType           `json:"type"`
	Function FunctionDefinition `json:"function"`
}

// FunctionDefinition describes a callable function tool.
type FunctionDefinition struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	Parameters  json.RawMessage `json:"parameters,omitempty"`
	Strict      bool            `json:"strict,omitempty"`
}

// ToolChoice configures either a tool-choice mode or a named function target.
type ToolChoice struct {
	Mode         ToolChoiceMode
	FunctionName string
}

// StopSequences configures one or more stop sequences.
type StopSequences struct {
	Single   string
	Multiple []string
}

// ChatCompletionRequest represents a DeepSeek chat completion request.
type ChatCompletionRequest struct {
	Messages         []Message       `json:"messages"`
	Model            string          `json:"model"`
	Thinking         *Thinking       `json:"thinking,omitempty"`
	ReasoningEffort  ReasoningEffort `json:"reasoning_effort,omitempty"`
	FrequencyPenalty *float64        `json:"frequency_penalty,omitempty"`
	MaxTokens        *int            `json:"max_tokens,omitempty"`
	PresencePenalty  *float64        `json:"presence_penalty,omitempty"`
	ResponseFormat   *ResponseFormat `json:"response_format,omitempty"`
	Stop             *StopSequences  `json:"stop,omitempty"`
	Stream           bool            `json:"stream,omitempty"`
	StreamOptions    *StreamOptions  `json:"stream_options,omitempty"`
	Temperature      *float64        `json:"temperature,omitempty"`
	TopP             *float64        `json:"top_p,omitempty"`
	Tools            []Tool          `json:"tools,omitempty"`
	ToolChoice       *ToolChoice     `json:"tool_choice,omitempty"`
	Logprobs         bool            `json:"logprobs,omitempty"`
	TopLogprobs      *int            `json:"top_logprobs,omitempty"`
}

// ChatCompletion represents a non-streamed DeepSeek chat completion response.
type ChatCompletion struct {
	ID                string                 `json:"id"`
	Choices           []ChatCompletionChoice `json:"choices"`
	Created           int64                  `json:"created"`
	Model             string                 `json:"model"`
	SystemFingerprint string                 `json:"system_fingerprint,omitempty"`
	Object            string                 `json:"object"`
	Usage             *Usage                 `json:"usage,omitempty"`
}

// ChatCompletionChoice contains a single chat completion result.
type ChatCompletionChoice struct {
	FinishReason FinishReason  `json:"finish_reason"`
	Index        int           `json:"index"`
	Message      Message       `json:"message"`
	Logprobs     *ChatLogprobs `json:"logprobs,omitempty"`
}

// ChatCompletionChunk represents a streamed DeepSeek chat completion chunk.
type ChatCompletionChunk struct {
	ID                string                      `json:"id"`
	Choices           []ChatCompletionChunkChoice `json:"choices"`
	Created           int64                       `json:"created"`
	Model             string                      `json:"model"`
	SystemFingerprint string                      `json:"system_fingerprint,omitempty"`
	Object            string                      `json:"object"`
	Usage             *Usage                      `json:"usage,omitempty"`
}

// ChatCompletionChunkChoice contains a streamed chat completion delta.
type ChatCompletionChunkChoice struct {
	Delta        DeltaMessage  `json:"delta"`
	FinishReason *FinishReason `json:"finish_reason"`
	Index        int           `json:"index"`
	Logprobs     *ChatLogprobs `json:"logprobs,omitempty"`
}

// DeltaMessage represents an incremental streamed message update.
type DeltaMessage struct {
	Role             MessageRole     `json:"role,omitempty"`
	Content          *string         `json:"content,omitempty"`
	ReasoningContent *string         `json:"reasoning_content,omitempty"`
	ToolCalls        []ToolCallDelta `json:"tool_calls,omitempty"`
}

// ToolCall represents a tool call returned by DeepSeek.
type ToolCall struct {
	ID       string       `json:"id"`
	Type     ToolType     `json:"type"`
	Function FunctionCall `json:"function"`
}

// ToolCallDelta represents a streamed tool-call delta.
type ToolCallDelta struct {
	Index    *int              `json:"index,omitempty"`
	ID       string            `json:"id,omitempty"`
	Type     ToolType          `json:"type,omitempty"`
	Function FunctionCallDelta `json:"function,omitempty"`
}

// FunctionCall describes a completed function call payload.
type FunctionCall struct {
	Name      string `json:"name"`
	Arguments string `json:"arguments"`
}

// FunctionCallDelta describes a streamed function-call payload fragment.
type FunctionCallDelta struct {
	Name      string `json:"name,omitempty"`
	Arguments string `json:"arguments,omitempty"`
}

// ChatLogprobs contains token-level log probability information for chat output.
type ChatLogprobs struct {
	Content          []TokenLogprob `json:"content,omitempty"`
	ReasoningContent []TokenLogprob `json:"reasoning_content,omitempty"`
}

// TokenLogprob describes the probability assigned to a generated token.
type TokenLogprob struct {
	Token       string       `json:"token"`
	Logprob     float64      `json:"logprob"`
	Bytes       []int        `json:"bytes"`
	TopLogprobs []TopLogprob `json:"top_logprobs"`
}

// TopLogprob describes an alternative token candidate.
type TopLogprob struct {
	Token   string  `json:"token"`
	Logprob float64 `json:"logprob"`
	Bytes   []int   `json:"bytes"`
}

// Usage contains token accounting returned by DeepSeek.
type Usage struct {
	CompletionTokens        int                     `json:"completion_tokens"`
	PromptTokens            int                     `json:"prompt_tokens"`
	PromptCacheHitTokens    int                     `json:"prompt_cache_hit_tokens,omitempty"`
	PromptCacheMissTokens   int                     `json:"prompt_cache_miss_tokens,omitempty"`
	TotalTokens             int                     `json:"total_tokens"`
	CompletionTokensDetails *CompletionTokenDetails `json:"completion_tokens_details,omitempty"`
}

// CompletionTokenDetails contains token breakdown details for a completion.
type CompletionTokenDetails struct {
	ReasoningTokens int `json:"reasoning_tokens,omitempty"`
}

// Text returns a pointer to the provided string.
func Text(value string) *string {
	return &value
}

// SystemMessage creates a system chat message.
func SystemMessage(content string) Message {
	return Message{Role: MessageRoleSystem, Content: Text(content)}
}

// UserMessage creates a user chat message.
func UserMessage(content string) Message {
	return Message{Role: MessageRoleUser, Content: Text(content)}
}

// AssistantMessage creates an assistant chat message.
func AssistantMessage(content string) Message {
	return Message{Role: MessageRoleAssistant, Content: Text(content)}
}

// ToolMessage creates a tool chat message.
func ToolMessage(toolCallID string, content string) Message {
	return Message{Role: MessageRoleTool, Content: Text(content), ToolCallID: toolCallID}
}

// EnableThinking enables DeepSeek thinking mode.
func EnableThinking() *Thinking {
	return &Thinking{Type: ThinkingTypeEnabled}
}

// DisableThinking disables DeepSeek thinking mode.
func DisableThinking() *Thinking {
	return &Thinking{Type: ThinkingTypeDisabled}
}

// JSONResponseFormat requests JSON object output.
func JSONResponseFormat() *ResponseFormat {
	return &ResponseFormat{Type: ResponseFormatJSONObject}
}

// TextResponseFormat requests plain text output.
func TextResponseFormat() *ResponseFormat {
	return &ResponseFormat{Type: ResponseFormatText}
}

// AutoToolChoice lets the model decide whether to call tools.
func AutoToolChoice() *ToolChoice {
	return &ToolChoice{Mode: ToolChoiceModeAuto}
}

// RequiredToolChoice requires the model to call tools.
func RequiredToolChoice() *ToolChoice {
	return &ToolChoice{Mode: ToolChoiceModeRequired}
}

// NoToolChoice prevents the model from calling tools.
func NoToolChoice() *ToolChoice {
	return &ToolChoice{Mode: ToolChoiceModeNone}
}

// NamedToolChoice forces the model to call a specific tool.
func NamedToolChoice(name string) *ToolChoice {
	return &ToolChoice{FunctionName: name}
}

// Stop creates a single stop sequence configuration.
func Stop(sequence string) *StopSequences {
	return &StopSequences{Single: sequence}
}

// Stops creates a multi-value stop sequence configuration.
func Stops(sequences ...string) *StopSequences {
	copyOf := make([]string, len(sequences))
	copy(copyOf, sequences)
	return &StopSequences{Multiple: copyOf}
}

// MarshalJSON encodes tool choice values in the DeepSeek request shape.
func (t ToolChoice) MarshalJSON() ([]byte, error) {
	if t.FunctionName != "" {
		payload := struct {
			Type     ToolType `json:"type"`
			Function struct {
				Name string `json:"name"`
			} `json:"function"`
		}{
			Type: ToolTypeFunction,
		}
		payload.Function.Name = t.FunctionName
		return json.Marshal(payload)
	}

	if t.Mode == "" {
		return []byte("null"), nil
	}

	return json.Marshal(string(t.Mode))
}

// UnmarshalJSON decodes both mode-based and named tool choices.
func (t *ToolChoice) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*t = ToolChoice{}
		return nil
	}

	var mode string
	if err := json.Unmarshal(data, &mode); err == nil {
		t.Mode = ToolChoiceMode(mode)
		t.FunctionName = ""
		return nil
	}

	var payload struct {
		Function struct {
			Name string `json:"name"`
		} `json:"function"`
	}
	if err := json.Unmarshal(data, &payload); err != nil {
		return err
	}

	t.Mode = ""
	t.FunctionName = payload.Function.Name
	return nil
}

// MarshalJSON encodes stop sequences as either a string or string array.
func (s StopSequences) MarshalJSON() ([]byte, error) {
	if len(s.Multiple) > 0 {
		return json.Marshal(s.Multiple)
	}

	return json.Marshal(s.Single)
}

// UnmarshalJSON decodes stop sequences from either a string or a string array.
func (s *StopSequences) UnmarshalJSON(data []byte) error {
	var single string
	if err := json.Unmarshal(data, &single); err == nil {
		s.Single = single
		s.Multiple = nil
		return nil
	}

	var multiple []string
	if err := json.Unmarshal(data, &multiple); err != nil {
		return err
	}

	s.Single = ""
	s.Multiple = multiple
	return nil
}

// CreateChatCompletion sends a non-streaming chat completion request.
func (c *Client) CreateChatCompletion(
	ctx context.Context,
	request ChatCompletionRequest,
) (*ChatCompletion, error) {
	if request.Stream {
		return nil, errChatNoStream
	}
	if err := request.validate(false); err != nil {
		return nil, err
	}

	var response ChatCompletion
	if err := c.doJSON(ctx, c.baseURL, http.MethodPost, "/chat/completions", request, &response); err != nil {
		return nil, err
	}

	return &response, nil
}

func (r ChatCompletionRequest) validate(stream bool) error {
	if strings.TrimSpace(r.Model) == "" {
		return errModelRequired
	}

	if len(r.Messages) == 0 {
		return errMessagesRequired
	}

	if r.TopLogprobs != nil && !r.Logprobs {
		return errTopLogprobsWithoutLog
	}

	if !stream && r.Stream {
		return errChatNoStream
	}

	for index, message := range r.Messages {
		if err := message.validate(index); err != nil {
			return err
		}
	}

	return nil
}

func (m Message) validate(index int) error {
	if m.Role == "" {
		return fmt.Errorf("messages[%d].role is required", index)
	}

	switch m.Role {
	case MessageRoleSystem, MessageRoleUser:
		if m.Content == nil || strings.TrimSpace(*m.Content) == "" {
			return fmt.Errorf("messages[%d].content is required", index)
		}
	case MessageRoleTool:
		if m.Content == nil {
			return fmt.Errorf("messages[%d].content is required", index)
		}
		if strings.TrimSpace(m.ToolCallID) == "" {
			return fmt.Errorf("messages[%d].tool_call_id is required", index)
		}
	case MessageRoleAssistant:
		if m.Content == nil && len(m.ToolCalls) == 0 {
			return fmt.Errorf("messages[%d].content or tool_calls is required", index)
		}
	default:
		return fmt.Errorf("messages[%d].role %q is not supported", index, m.Role)
	}

	return nil
}
