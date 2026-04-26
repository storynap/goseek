package deepseek

import (
	"context"
	"net/http"
)

// UserBalance contains the current DeepSeek account balance state.
type UserBalance struct {
	IsAvailable  bool          `json:"is_available"`
	BalanceInfos []BalanceInfo `json:"balance_infos"`
}

// BalanceInfo describes a single currency balance entry.
type BalanceInfo struct {
	Currency        string `json:"currency"`
	TotalBalance    string `json:"total_balance"`
	GrantedBalance  string `json:"granted_balance"`
	ToppedUpBalance string `json:"topped_up_balance"`
}

// GetUserBalance returns the caller's current DeepSeek balance information.
func (c *Client) GetUserBalance(ctx context.Context) (*UserBalance, error) {
	var response UserBalance
	if err := c.doJSON(ctx, c.baseURL, http.MethodGet, "/user/balance", nil, &response); err != nil {
		return nil, err
	}

	return &response, nil
}
