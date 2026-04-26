package deepseek

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNewClientRequiresAPIKey(t *testing.T) {
	t.Parallel()

	_, err := NewClient("")
	if !errors.Is(err, errAPIKeyRequired) {
		t.Fatalf("NewClient() error = %v, want %v", err, errAPIKeyRequired)
	}
}

func TestCreateChatCompletion(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Fatalf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/chat/completions" {
			t.Fatalf("path = %s, want /chat/completions", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-key" {
			t.Fatalf("authorization = %q", got)
		}

		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"id":"chat-1","choices":[{"finish_reason":"stop","index":0,"message":{"role":"assistant","content":"hello","reasoning_content":"brief reasoning","tool_calls":[{"id":"call_1","type":"function","function":{"name":"lookup_weather","arguments":"{\"city\":\"Paris\"}"}}]}}],"created":1,"model":"deepseek-v4-pro","object":"chat.completion","usage":{"completion_tokens":10,"prompt_tokens":20,"prompt_cache_hit_tokens":5,"prompt_cache_miss_tokens":15,"total_tokens":30,"completion_tokens_details":{"reasoning_tokens":3}}}`)
	}))
	defer server.Close()

	client, err := NewClient(
		"test-key",
		WithBaseURL(server.URL),
		WithBetaBaseURL(server.URL),
	)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	response, err := client.CreateChatCompletion(context.Background(), ChatCompletionRequest{
		Model:    ModelDeepSeekV4Pro,
		Messages: []Message{UserMessage("hello")},
		Thinking: EnableThinking(),
	})
	if err != nil {
		t.Fatalf("CreateChatCompletion() error = %v", err)
	}

	if response.ID != "chat-1" {
		t.Fatalf("response.ID = %q, want chat-1", response.ID)
	}
	if response.Usage == nil || response.Usage.PromptCacheHitTokens != 5 {
		t.Fatalf("response.Usage.PromptCacheHitTokens = %v, want 5", response.Usage)
	}
	if len(response.Choices) != 1 {
		t.Fatalf("len(response.Choices) = %d, want 1", len(response.Choices))
	}
	if response.Choices[0].Message.ReasoningContent == nil || *response.Choices[0].Message.ReasoningContent != "brief reasoning" {
		t.Fatalf("reasoning_content = %v, want brief reasoning", response.Choices[0].Message.ReasoningContent)
	}
	if len(response.Choices[0].Message.ToolCalls) != 1 {
		t.Fatalf("len(tool_calls) = %d, want 1", len(response.Choices[0].Message.ToolCalls))
	}
}

func TestCreateChatCompletionContextCancellation(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer server.Close()

	client, err := NewClient(
		"test-key",
		WithBaseURL(server.URL),
		WithBetaBaseURL(server.URL),
	)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err = client.CreateChatCompletion(ctx, ChatCompletionRequest{
		Model:    ModelDeepSeekV4Pro,
		Messages: []Message{UserMessage("hello")},
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("CreateChatCompletion() error = %v, want context.Canceled", err)
	}
}

func TestListModels(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"object":"list","data":[{"id":"deepseek-v4-flash","object":"model","owned_by":"deepseek"}]}`)
	}))
	defer server.Close()

	client, err := NewClient(
		"test-key",
		WithBaseURL(server.URL),
		WithBetaBaseURL(server.URL),
	)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	response, err := client.ListModels(context.Background())
	if err != nil {
		t.Fatalf("ListModels() error = %v", err)
	}
	if len(response.Data) != 1 || response.Data[0].ID != ModelDeepSeekV4Flash {
		t.Fatalf("models = %#v, want deepseek-v4-flash", response.Data)
	}
}

func TestGetUserBalance(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"is_available":true,"balance_infos":[{"currency":"USD","total_balance":"110.00","granted_balance":"10.00","topped_up_balance":"100.00"}]}`)
	}))
	defer server.Close()

	client, err := NewClient(
		"test-key",
		WithBaseURL(server.URL),
		WithBetaBaseURL(server.URL),
	)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	response, err := client.GetUserBalance(context.Background())
	if err != nil {
		t.Fatalf("GetUserBalance() error = %v", err)
	}
	if len(response.BalanceInfos) != 1 || response.BalanceInfos[0].Currency != "USD" {
		t.Fatalf("balance infos = %#v, want USD entry", response.BalanceInfos)
	}
}

func TestCreateCompletionUsesBetaBaseURL(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/beta/completions" {
			t.Fatalf("path = %s, want /beta/completions", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"id":"completion-1","choices":[{"finish_reason":"stop","index":0,"text":"middle"}],"created":1,"model":"deepseek-v4-pro","object":"text_completion","usage":{"completion_tokens":5,"prompt_tokens":5,"total_tokens":10}}`)
	}))
	defer server.Close()

	client, err := NewClient(
		"test-key",
		WithBaseURL("https://example.invalid"),
		WithBetaBaseURL(server.URL+"/beta"),
	)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	response, err := client.CreateCompletion(context.Background(), CompletionRequest{
		Model:  ModelDeepSeekV4Pro,
		Prompt: "before",
	})
	if err != nil {
		t.Fatalf("CreateCompletion() error = %v", err)
	}
	if len(response.Choices) != 1 || response.Choices[0].Text != "middle" {
		t.Fatalf("choices = %#v, want text middle", response.Choices)
	}
}

func TestCreateChatCompletionReturnsAPIError(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		_, _ = io.WriteString(w, `{"error":{"message":"rate limit reached"}}`)
	}))
	defer server.Close()

	client, err := NewClient(
		"test-key",
		WithBaseURL(server.URL),
		WithBetaBaseURL(server.URL),
	)
	if err != nil {
		t.Fatalf("NewClient() error = %v", err)
	}

	_, err = client.CreateChatCompletion(context.Background(), ChatCompletionRequest{
		Model:    ModelDeepSeekV4Pro,
		Messages: []Message{UserMessage("hello")},
	})
	if err == nil {
		t.Fatal("CreateChatCompletion() error = nil, want APIError")
	}

	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error type = %T, want *APIError", err)
	}
	if apiErr.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("apiErr.StatusCode = %d, want %d", apiErr.StatusCode, http.StatusTooManyRequests)
	}
	if apiErr.Message != "rate limit reached" {
		t.Fatalf("apiErr.Message = %q, want rate limit reached", apiErr.Message)
	}
	if !strings.Contains(string(apiErr.Body), "rate limit reached") {
		t.Fatalf("apiErr.Body = %q, want raw error payload", string(apiErr.Body))
	}
}
