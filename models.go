package deepseek

import (
	"context"
	"net/http"
)

// ModelList contains the models returned by the DeepSeek API.
type ModelList struct {
	Object string  `json:"object"`
	Data   []Model `json:"data"`
}

// Model contains basic information about a DeepSeek model.
type Model struct {
	ID      string `json:"id"`
	Object  string `json:"object"`
	OwnedBy string `json:"owned_by"`
}

// ListModels returns the currently available DeepSeek models.
func (c *Client) ListModels(ctx context.Context) (*ModelList, error) {
	var response ModelList
	if err := c.doJSON(ctx, c.baseURL, http.MethodGet, "/models", nil, &response); err != nil {
		return nil, err
	}

	return &response, nil
}
