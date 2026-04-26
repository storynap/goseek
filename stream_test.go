package deepseek

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSSEReaderIgnoresKeepAliveComments(t *testing.T) {
	t.Parallel()

	reader := newSSEReader(strings.NewReader(": keep-alive\n\ndata: {\"id\":\"chunk-1\"}\n\n"))
	payload, err := reader.Next()
	if err != nil {
		t.Fatalf("Next() error = %v", err)
	}
	if string(payload) != `{"id":"chunk-1"}` {
		t.Fatalf("payload = %s", payload)
	}
}

func TestChatCompletionStreamRecv(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, ": keep-alive\n\n")
		_, _ = io.WriteString(w, "data: {\"id\":\"chunk-1\",\"choices\":[{\"index\":0,\"delta\":{\"role\":\"assistant\",\"content\":\"Hel\"},\"finish_reason\":null}],\"created\":1,\"model\":\"deepseek-v4-pro\",\"object\":\"chat.completion.chunk\"}\n\n")
		_, _ = io.WriteString(w, "data: {\"id\":\"chunk-1\",\"choices\":[],\"created\":1,\"model\":\"deepseek-v4-pro\",\"object\":\"chat.completion.chunk\",\"usage\":{\"completion_tokens\":1,\"prompt_tokens\":1,\"total_tokens\":2}}\n\n")
		_, _ = io.WriteString(w, "data: [DONE]\n\n")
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

	stream, err := client.CreateChatCompletionStream(context.Background(), ChatCompletionRequest{
		Model:    ModelDeepSeekV4Pro,
		Messages: []Message{UserMessage("hello")},
	})
	if err != nil {
		t.Fatalf("CreateChatCompletionStream() error = %v", err)
	}
	defer stream.Close()

	chunk, err := stream.Recv()
	if err != nil {
		t.Fatalf("Recv() error = %v", err)
	}
	if len(chunk.Choices) != 1 || chunk.Choices[0].Delta.Content == nil || *chunk.Choices[0].Delta.Content != "Hel" {
		t.Fatalf("first chunk = %#v, want content delta Hel", chunk)
	}

	usageChunk, err := stream.Recv()
	if err != nil {
		t.Fatalf("Recv() usage error = %v", err)
	}
	if usageChunk.Usage == nil || usageChunk.Usage.TotalTokens != 2 {
		t.Fatalf("usage chunk = %#v, want usage total 2", usageChunk)
	}

	_, err = stream.Recv()
	if err != io.EOF {
		t.Fatalf("Recv() after DONE error = %v, want io.EOF", err)
	}
}
