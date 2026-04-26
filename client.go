package deepseek

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const (
	// DefaultBaseURL is the standard DeepSeek API endpoint.
	DefaultBaseURL = "https://api.deepseek.com"
	// DefaultBetaBaseURL is the DeepSeek beta API endpoint.
	DefaultBetaBaseURL = "https://api.deepseek.com/beta"
	defaultUserAgent   = "goseek/dev"
)

var (
	errAPIKeyRequired        = errors.New("api key is required")
	errHTTPClientRequired    = errors.New("http client is required")
	errModelRequired         = errors.New("model is required")
	errMessagesRequired      = errors.New("at least one message is required")
	errTopLogprobsWithoutLog = errors.New("top_logprobs requires logprobs to be true")
	errPromptRequired        = errors.New("prompt is required")
	errCompletionNoStream    = errors.New("stream must be false; streaming FIM completions are not implemented")
	errChatNoStream          = errors.New("stream must be false; use CreateChatCompletionStream instead")
)

// Option configures a Client.
type Option func(*clientOptions) error

type clientOptions struct {
	baseURL     string
	betaBaseURL string
	httpClient  *http.Client
	userAgent   string
}

// Client sends requests to the DeepSeek API.
type Client struct {
	apiKey      string
	baseURL     *url.URL
	betaBaseURL *url.URL
	httpClient  *http.Client
	userAgent   string
}

// NewClient creates a new DeepSeek client with the provided API key.
func NewClient(apiKey string, opts ...Option) (*Client, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, errAPIKeyRequired
	}

	options := clientOptions{
		baseURL:     DefaultBaseURL,
		betaBaseURL: DefaultBetaBaseURL,
		httpClient:  http.DefaultClient,
		userAgent:   defaultUserAgent,
	}

	for _, opt := range opts {
		if err := opt(&options); err != nil {
			return nil, err
		}
	}

	baseURL, err := parseBaseURL(options.baseURL)
	if err != nil {
		return nil, fmt.Errorf("parse base url: %w", err)
	}

	betaBaseURL, err := parseBaseURL(options.betaBaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse beta base url: %w", err)
	}

	return &Client{
		apiKey:      apiKey,
		baseURL:     baseURL,
		betaBaseURL: betaBaseURL,
		httpClient:  options.httpClient,
		userAgent:   strings.TrimSpace(options.userAgent),
	}, nil
}

// WithBaseURL overrides the standard DeepSeek API base URL.
func WithBaseURL(rawURL string) Option {
	return func(options *clientOptions) error {
		if strings.TrimSpace(rawURL) == "" {
			return errors.New("base url is required")
		}

		options.baseURL = rawURL
		return nil
	}
}

// WithBetaBaseURL overrides the DeepSeek beta API base URL.
func WithBetaBaseURL(rawURL string) Option {
	return func(options *clientOptions) error {
		if strings.TrimSpace(rawURL) == "" {
			return errors.New("beta base url is required")
		}

		options.betaBaseURL = rawURL
		return nil
	}
}

// WithHTTPClient overrides the HTTP client used for transport.
func WithHTTPClient(client *http.Client) Option {
	return func(options *clientOptions) error {
		if client == nil {
			return errHTTPClientRequired
		}

		options.httpClient = client
		return nil
	}
}

// WithUserAgent overrides the default user agent string.
func WithUserAgent(userAgent string) Option {
	return func(options *clientOptions) error {
		if strings.TrimSpace(userAgent) == "" {
			return errors.New("user agent is required")
		}

		options.userAgent = userAgent
		return nil
	}
}

func parseBaseURL(rawURL string) (*url.URL, error) {
	trimmed := strings.TrimRight(strings.TrimSpace(rawURL), "/")
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return nil, err
	}

	if parsed.Scheme == "" || parsed.Host == "" {
		return nil, fmt.Errorf("invalid base url %q", rawURL)
	}

	return parsed, nil
}

func (c *Client) doJSON(
	ctx context.Context,
	baseURL *url.URL,
	method string,
	path string,
	body any,
	out any,
) error {
	request, err := c.newRequest(ctx, baseURL, method, path, body)
	if err != nil {
		return err
	}

	response, err := c.httpClient.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return newAPIError(response)
	}

	decoder := json.NewDecoder(response.Body)
	if err := decoder.Decode(out); err != nil {
		return fmt.Errorf("decode response: %w", err)
	}

	return nil
}

func (c *Client) newRequest(
	ctx context.Context,
	baseURL *url.URL,
	method string,
	path string,
	body any,
) (*http.Request, error) {
	var requestBody io.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("marshal request: %w", err)
		}

		requestBody = bytes.NewReader(payload)
	}

	endpoint := *baseURL
	endpoint.Path = joinURLPath(baseURL.Path, path)
	request, err := http.NewRequestWithContext(ctx, method, endpoint.String(), requestBody)
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	request.Header.Set("Authorization", "Bearer "+c.apiKey)
	request.Header.Set("Accept", "application/json")
	if c.userAgent != "" {
		request.Header.Set("User-Agent", c.userAgent)
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}

	return request, nil
}

func joinURLPath(basePath string, path string) string {
	trimmedBase := strings.TrimRight(basePath, "/")
	trimmedPath := strings.TrimLeft(path, "/")

	if trimmedBase == "" {
		return "/" + trimmedPath
	}

	return trimmedBase + "/" + trimmedPath
}
