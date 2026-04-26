package deepseek

import (
	"encoding/json"
	"testing"
)

func TestToolChoiceMarshalNamedFunction(t *testing.T) {
	t.Parallel()

	data, err := json.Marshal(NamedToolChoice("lookup_weather"))
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if string(data) != `{"type":"function","function":{"name":"lookup_weather"}}` {
		t.Fatalf("json = %s", data)
	}
}

func TestToolChoiceMarshalMode(t *testing.T) {
	t.Parallel()

	data, err := json.Marshal(AutoToolChoice())
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if string(data) != `"auto"` {
		t.Fatalf("json = %s, want %q", data, `"auto"`)
	}
}

func TestStopSequencesMarshalArray(t *testing.T) {
	t.Parallel()

	data, err := json.Marshal(Stops("one", "two"))
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if string(data) != `["one","two"]` {
		t.Fatalf("json = %s", data)
	}
}

func TestChatCompletionRequestValidateRejectsTopLogprobsWithoutLogprobs(t *testing.T) {
	t.Parallel()

	topLogprobs := 2
	err := (ChatCompletionRequest{
		Model:       ModelDeepSeekV4Pro,
		Messages:    []Message{UserMessage("hello")},
		TopLogprobs: &topLogprobs,
	}).validate(false)
	if err != errTopLogprobsWithoutLog {
		t.Fatalf("validate() error = %v, want %v", err, errTopLogprobsWithoutLog)
	}
}

func TestAssistantMessageAllowsToolCallsWithoutContent(t *testing.T) {
	t.Parallel()

	message := Message{
		Role: MessageRoleAssistant,
		ToolCalls: []ToolCall{{
			ID:   "call_1",
			Type: ToolTypeFunction,
			Function: FunctionCall{
				Name:      "lookup_weather",
				Arguments: `{"city":"Paris"}`,
			},
		}},
	}

	if err := message.validate(0); err != nil {
		t.Fatalf("validate() error = %v", err)
	}
}
