package deepseek_test

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"

	deepseek "github.com/storynap/goseek"
)

func ExampleClient_CreateChatCompletion() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"id":"chat-1","choices":[{"finish_reason":"stop","index":0,"message":{"role":"assistant","content":"Hello back!"}}],"created":1,"model":"deepseek-v4-pro","object":"chat.completion"}`)
	}))
	defer server.Close()

	client, err := deepseek.NewClient(
		"test-key",
		deepseek.WithBaseURL(server.URL),
		deepseek.WithBetaBaseURL(server.URL+"/beta"),
	)
	if err != nil {
		fmt.Println(err)
		return
	}

	response, _ := client.CreateChatCompletion(context.Background(), deepseek.ChatCompletionRequest{
		Model:    deepseek.ModelDeepSeekV4Pro,
		Messages: []deepseek.Message{deepseek.UserMessage("Hello")},
	})

	fmt.Println(*response.Choices[0].Message.Content)
	// Output: Hello back!
}

func ExampleClient_CreateChatCompletionStream() {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		_, _ = io.WriteString(w, "data: {\"id\":\"chunk-1\",\"choices\":[{\"index\":0,\"delta\":{\"role\":\"assistant\",\"content\":\"Hi\"},\"finish_reason\":null}],\"created\":1,\"model\":\"deepseek-v4-pro\",\"object\":\"chat.completion.chunk\"}\n\n")
		_, _ = io.WriteString(w, "data: [DONE]\n\n")
	}))
	defer server.Close()

	client, err := deepseek.NewClient(
		"test-key",
		deepseek.WithBaseURL(server.URL),
		deepseek.WithBetaBaseURL(server.URL+"/beta"),
	)
	if err != nil {
		fmt.Println(err)
		return
	}

	stream, _ := client.CreateChatCompletionStream(context.Background(), deepseek.ChatCompletionRequest{
		Model:    deepseek.ModelDeepSeekV4Pro,
		Messages: []deepseek.Message{deepseek.UserMessage("Hello")},
	})
	if stream == nil {
		return
	}
	defer stream.Close()

	chunk, _ := stream.Recv()
	fmt.Println(*chunk.Choices[0].Delta.Content)
	// Output: Hi
}

func Example_thinkingModeToolCalls() {
	messages := []deepseek.Message{
		deepseek.UserMessage("What's the weather in Paris tomorrow?"),
	}

	assistant := deepseek.Message{
		Role:             deepseek.MessageRoleAssistant,
		Content:          deepseek.Text("Let me check that."),
		ReasoningContent: deepseek.Text("I should call the weather tool."),
		ToolCalls: []deepseek.ToolCall{{
			ID:   "call_1",
			Type: deepseek.ToolTypeFunction,
			Function: deepseek.FunctionCall{
				Name:      "get_weather",
				Arguments: `{"location":"Paris","date":"2026-04-27"}`,
			},
		}},
	}

	messages = append(messages, assistant)
	messages = append(messages, deepseek.ToolMessage("call_1", "Cloudy 7~13C"))

	fmt.Println(len(messages))
	// Output: 3
}
