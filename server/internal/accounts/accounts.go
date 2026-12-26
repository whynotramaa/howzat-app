package accounts

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type Client struct {
	base *url.URL
	key  string
	http *http.Client
}

func New(base *url.URL, key string) *Client {
	return &Client{base: base, key: key, http: &http.Client{Timeout: 5 * time.Second}}
}

func (c *Client) Email(ctx context.Context, userID string) (string, error) {
	res, err := c.call(ctx, http.MethodGet, userID)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("auth returned %d", res.StatusCode)
	}
	var user struct{ Email string }
	return user.Email, json.NewDecoder(res.Body).Decode(&user)
}

func (c *Client) Delete(ctx context.Context, userID string) error {
	res, err := c.call(ctx, http.MethodDelete, userID)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		return fmt.Errorf("auth returned %d", res.StatusCode)
	}
	return nil
}

func (c *Client) call(ctx context.Context, method, userID string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, c.base.JoinPath("internal", "users", userID).String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Internal-Key", c.key)
	return c.http.Do(req)
}
