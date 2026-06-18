package walletclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/rnikrozoft/pramool-backoffice-core/model/dto"
)

type Client struct {
	BaseURL string
	Secret  string
	HTTP    *http.Client
}

func New(baseURL, secret string) *Client {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	return &Client{
		BaseURL: baseURL,
		Secret:  strings.TrimSpace(secret),
		HTTP:    &http.Client{Timeout: 90 * time.Second},
	}
}

func (c *Client) PlatformRevenue(ctx context.Context) (*dto.PlatformRevenueResponse, error) {
	var out dto.PlatformRevenueResponse
	if err := c.get(ctx, "/admin/platform/revenue", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) PlatformWithdraw(ctx context.Context, adminID int, amountBaht int64) (*dto.PlatformWithdrawResponse, error) {
	body, _ := json.Marshal(map[string]any{
		"admin_id":    adminID,
		"amount_baht": amountBaht,
	})
	var out dto.PlatformWithdrawResponse
	if err := c.do(ctx, http.MethodPost, "/admin/platform/withdraw", body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) ListPlatformWithdrawals(ctx context.Context) (*dto.PlatformWithdrawListResponse, error) {
	var out dto.PlatformWithdrawListResponse
	if err := c.get(ctx, "/admin/platform/withdrawals", &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func (c *Client) get(ctx context.Context, path string, out any) error {
	return c.do(ctx, http.MethodGet, path, nil, out)
}

func (c *Client) do(ctx context.Context, method, path string, body []byte, out any) error {
	if c.BaseURL == "" {
		return fmt.Errorf("WALLET_SERVICE_URL not configured")
	}
	req, err := http.NewRequestWithContext(ctx, method, c.BaseURL+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.Secret != "" {
		req.Header.Set("X-Internal-Secret", c.Secret)
	}

	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var errBody struct {
			Message string `json:"message"`
		}
		_ = json.Unmarshal(raw, &errBody)
		msg := strings.TrimSpace(errBody.Message)
		if msg == "" {
			msg = fmt.Sprintf("wallet service error (%d)", resp.StatusCode)
		}
		return fmt.Errorf("%s", msg)
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return err
	}
	return nil
}
