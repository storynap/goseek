package deepseek

import (
	"context"
	"net/http"
	"strings"
)

// CompletionRequest represents a DeepSeek FIM completion request.
type CompletionRequest struct {
	Model            string         `json:"model"`
	Prompt           string         `json:"prompt"`
	Echo             bool           `json:"echo,omitempty"`
	FrequencyPenalty *float64       `json:"frequency_penalty,omitempty"`
	Logprobs         *int           `json:"logprobs,omitempty"`
	MaxTokens        *int           `json:"max_tokens,omitempty"`
	PresencePenalty  *float64       `json:"presence_penalty,omitempty"`
	Stop             *StopSequences `json:"stop,omitempty"`
	Stream           bool           `json:"stream,omitempty"`
	StreamOptions    *StreamOptions `json:"stream_options,omitempty"`
	Suffix           *string        `json:"suffix,omitempty"`
	Temperature      *float64       `json:"temperature,omitempty"`
	TopP             *float64       `json:"top_p,omitempty"`
}

// Completion represents a non-streaming FIM completion response.
type Completion struct {
	ID                string             `json:"id"`
	Choices           []CompletionChoice `json:"choices"`
	Created           int64              `json:"created"`
	Model             string             `json:"model"`
	SystemFingerprint string             `json:"system_fingerprint,omitempty"`
	Object            string             `json:"object"`
	Usage             *Usage             `json:"usage,omitempty"`
}

// CompletionChoice contains a single FIM completion result.
type CompletionChoice struct {
	FinishReason FinishReason        `json:"finish_reason"`
	Index        int                 `json:"index"`
	Logprobs     *CompletionLogprobs `json:"logprobs,omitempty"`
	Text         string              `json:"text"`
}

// CompletionLogprobs contains token log probabilities for FIM completions.
type CompletionLogprobs struct {
	TextOffset    []int                `json:"text_offset"`
	TokenLogprobs []float64            `json:"token_logprobs"`
	Tokens        []string             `json:"tokens"`
	TopLogprobs   []map[string]float64 `json:"top_logprobs"`
}

// CreateCompletion sends a DeepSeek beta FIM completion request.
func (c *Client) CreateCompletion(ctx context.Context, request CompletionRequest) (*Completion, error) {
	if err := request.validate(); err != nil {
		return nil, err
	}

	var response Completion
	if err := c.doJSON(ctx, c.betaBaseURL, http.MethodPost, "/completions", request, &response); err != nil {
		return nil, err
	}

	return &response, nil
}

func (r CompletionRequest) validate() error {
	if strings.TrimSpace(r.Model) == "" {
		return errModelRequired
	}

	if strings.TrimSpace(r.Prompt) == "" {
		return errPromptRequired
	}

	if r.Stream {
		return errCompletionNoStream
	}

	return nil
}
