package deepseek

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// ChatCompletionStream consumes streamed chat completion chunks.
type ChatCompletionStream struct {
	body   io.ReadCloser
	reader *sseReader
	closed bool
}

// CreateChatCompletionStream sends a streaming chat completion request.
func (c *Client) CreateChatCompletionStream(
	ctx context.Context,
	request ChatCompletionRequest,
) (*ChatCompletionStream, error) {
	if err := request.validate(true); err != nil {
		return nil, err
	}

	request.Stream = true
	httpRequest, err := c.newRequest(ctx, c.baseURL, http.MethodPost, "/chat/completions", request)
	if err != nil {
		return nil, err
	}
	httpRequest.Header.Set("Accept", "text/event-stream")

	response, err := c.httpClient.Do(httpRequest)
	if err != nil {
		return nil, err
	}

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		defer response.Body.Close()
		return nil, newAPIError(response)
	}

	return &ChatCompletionStream{
		body:   response.Body,
		reader: newSSEReader(response.Body),
	}, nil
}

// Recv returns the next streamed chat completion chunk.
func (s *ChatCompletionStream) Recv() (*ChatCompletionChunk, error) {
	if s.closed {
		return nil, io.EOF
	}

	payload, err := s.reader.Next()
	if err != nil {
		if err == io.EOF {
			_ = s.Close()
		}
		return nil, err
	}

	if bytes.Equal(payload, []byte("[DONE]")) {
		_ = s.Close()
		return nil, io.EOF
	}

	var chunk ChatCompletionChunk
	if err := json.Unmarshal(payload, &chunk); err != nil {
		_ = s.Close()
		return nil, fmt.Errorf("decode chat completion chunk: %w", err)
	}

	return &chunk, nil
}

// Close closes the underlying streaming response body.
func (s *ChatCompletionStream) Close() error {
	if s.closed {
		return nil
	}

	s.closed = true
	return s.body.Close()
}

type sseReader struct {
	reader *bufio.Reader
}

func newSSEReader(reader io.Reader) *sseReader {
	return &sseReader{reader: bufio.NewReader(reader)}
}

func (r *sseReader) Next() ([]byte, error) {
	var data bytes.Buffer

	for {
		line, err := r.reader.ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return nil, err
		}

		trimmed := strings.TrimRight(line, "\r\n")
		switch {
		case strings.HasPrefix(trimmed, ":"):
			// DeepSeek sends keep-alive comments while the request remains open.
		case strings.HasPrefix(trimmed, "data:"):
			payload := strings.TrimPrefix(trimmed, "data:")
			payload = strings.TrimPrefix(payload, " ")
			data.WriteString(payload)
			data.WriteByte('\n')
		case trimmed == "":
			if data.Len() > 0 {
				return bytes.TrimRight(data.Bytes(), "\n"), nil
			}
		}

		if errors.Is(err, io.EOF) {
			if data.Len() > 0 {
				return bytes.TrimRight(data.Bytes(), "\n"), nil
			}
			return nil, io.EOF
		}
	}
}
