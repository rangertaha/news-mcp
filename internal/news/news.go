// SPDX-License-Identifier: MIT

// Package news holds the connection to the news provider that the per-area tool
// packages (headlines, …) share.
package news

import (
	"fmt"

	"github.com/rangertaha/news-mcp/internal/client"
)

// apiKeyHeader is the request header NewsAPI expects the key in.
const apiKeyHeader = "X-Api-Key"

// Clients bundles the REST clients needed to reach the news API. There is a
// single host today, but the struct mirrors the multi-host pattern so new
// providers can be added without churning call sites.
type Clients struct {
	// API reaches the news provider's REST host.
	API *client.Client
}

// NewClients builds the news API client for the given base URL, authenticated
// with an API key sent in the provider's key header.
func NewClients(baseURL, apiKey string, opts ...client.Option) (*Clients, error) {
	auth := client.NewAPIKeyHeaderAuthorizer(apiKeyHeader, apiKey)
	base := append([]client.Option{client.WithUserAgent("news-mcp")}, opts...)

	api, err := client.New(baseURL, auth, base...)
	if err != nil {
		return nil, fmt.Errorf("creating news client: %w", err)
	}
	return &Clients{API: api}, nil
}
