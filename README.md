# goseek

`goseek` is a native Go SDK for the DeepSeek v4 API. It exposes typed request and response models for DeepSeek-specific features such as thinking mode, `reasoning_content`, tool-call round-tripping, JSON output, prompt cache usage, and streaming chat completions.

## Getting Started

```bash
go get github.com/storynap/goseek
```

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"

    deepseek "github.com/storynap/goseek"
)

func main() {
    client, err := deepseek.NewClient(os.Getenv("DEEPSEEK_API_KEY"))
    if err != nil {
        log.Fatal(err)
    }

    response, err := client.CreateChatCompletion(context.Background(), deepseek.ChatCompletionRequest{
        Model:    deepseek.ModelDeepSeekV4Pro,
        Messages: []deepseek.Message{deepseek.UserMessage("Hello!")},
    })
    if err != nil {
        log.Fatal(err)
    }

    fmt.Println(*response.Choices[0].Message.Content)
}
```

## Features

- typed chat completion requests and responses
- streaming chat completions with SSE keep-alive handling
- model listing and user balance lookup
- beta FIM completions through the beta base URL
- DeepSeek-specific fields including `thinking`, `reasoning_content`, tool calls, finish reasons, and prompt cache usage
- inspectable API errors with raw response bodies

## Thinking Mode

Use `Thinking` and `ReasoningEffort` on `ChatCompletionRequest`.

```go
request := deepseek.ChatCompletionRequest{
    Model:           deepseek.ModelDeepSeekV4Pro,
    Messages:        []deepseek.Message{deepseek.UserMessage("Solve step by step")},
    Thinking:        deepseek.EnableThinking(),
    ReasoningEffort: deepseek.ReasoningEffortHigh,
}
```

DeepSeek may return `reasoning_content` on assistant messages. If the model made tool calls during a thinking-mode turn, keep that `reasoning_content` when you append the assistant message back into later requests.

## JSON Output

Use `JSONResponseFormat()` and still instruct the model to answer with JSON in your prompt.

```go
request := deepseek.ChatCompletionRequest{
    Model:          deepseek.ModelDeepSeekV4Pro,
    Messages:       []deepseek.Message{deepseek.SystemMessage("Return valid json only"), deepseek.UserMessage("json: {\"ok\":true}")},
    ResponseFormat: deepseek.JSONResponseFormat(),
}
```

## Tool Calls

Define tools with JSON schema payloads and optionally force or disable tool usage with `ToolChoice`.

```go
request := deepseek.ChatCompletionRequest{
    Model:    deepseek.ModelDeepSeekV4Pro,
    Messages: []deepseek.Message{deepseek.UserMessage("What is the weather in Paris?")},
    Tools: []deepseek.Tool{{
        Type: deepseek.ToolTypeFunction,
        Function: deepseek.FunctionDefinition{
            Name:       "get_weather",
            Description: "Look up weather",
            Parameters: json.RawMessage(`{"type":"object","properties":{"city":{"type":"string"}},"required":["city"]}`),
        },
    }},
    ToolChoice: deepseek.AutoToolChoice(),
}
```

## Streaming

```go
stream, err := client.CreateChatCompletionStream(ctx, deepseek.ChatCompletionRequest{
    Model:    deepseek.ModelDeepSeekV4Pro,
    Messages: []deepseek.Message{deepseek.UserMessage("Stream a short greeting")},
})
if err != nil {
    return err
}
defer stream.Close()

for {
    chunk, err := stream.Recv()
    if err == io.EOF {
        break
    }
    if err != nil {
        return err
    }

    if len(chunk.Choices) > 0 && chunk.Choices[0].Delta.Content != nil {
        fmt.Print(*chunk.Choices[0].Delta.Content)
    }
}
```

The stream parser ignores SSE keep-alive comments and returns `io.EOF` after the terminal `[DONE]` event.

## Beta Endpoint Usage

FIM completions use the DeepSeek beta base URL by default. Override it with `WithBetaBaseURL` if needed.

```go
client, err := deepseek.NewClient(
    os.Getenv("DEEPSEEK_API_KEY"),
    deepseek.WithBetaBaseURL("https://api.deepseek.com/beta"),
)
```

## Error Handling

Non-2xx responses return `*deepseek.APIError` with:

- `StatusCode`
- `Status`
- `Header`
- `Body`
- best-effort `Message`

## Development

```bash
make fmt
make test
make test-integration
```

The integration suite requires `DEEPSEEK_API_KEY` and runs only with `-tags=integration`.

## License

MIT
