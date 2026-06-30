// SPDX-License-Identifier: MIT

package news

import (
	"context"
	"net/url"
)

// Check verifies connectivity and credentials by requesting a single headline.
// It returns the provider status string (e.g. "ok") on success.
func Check(ctx context.Context, c *Clients) (string, error) {
	q := url.Values{}
	q.Set("country", "us")
	q.Set("pageSize", "1")
	var out struct {
		Status       string `json:"status"`
		TotalResults int    `json:"totalResults"`
	}
	if err := c.API.GetJSON(ctx, "/top-headlines", q, &out); err != nil {
		return "", err
	}
	return out.Status, nil
}
