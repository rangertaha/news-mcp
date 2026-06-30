// SPDX-License-Identifier: MIT

package headlines

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/rangertaha/news-mcp/internal/news"
	"github.com/rangertaha/news-mcp/internal/server"
)

// Register adds the headlines toolset to the server.
func Register(s *server.Server, c *news.Clients) {
	s.NoteToolset(Name)
	svc := &service{c: c}

	server.Register(s, server.ToolDef{
		Name:        "headlines_top",
		Title:       "Top headlines",
		Description: "List breaking news headlines, optionally filtered by country (ISO 2-letter), category, or a search query.",
	}, svc.top)

	server.Register(s, server.ToolDef{
		Name:        "headlines_search",
		Title:       "Search articles",
		Description: "Search news articles across the provider's full index by query, with optional language and sort order.",
	}, svc.search)
}

// --- Tool input types (schemas are inferred from these structs) ---

// TopInput filters the top-headlines feed.
type TopInput struct {
	Country  string `json:"country,omitempty" jsonschema:"ISO 3166-1 two-letter country code, e.g. us (optional)"`
	Category string `json:"category,omitempty" jsonschema:"category: business, entertainment, general, health, science, sports, technology (optional)"`
	Query    string `json:"query,omitempty" jsonschema:"free-text keywords to filter headlines (optional)"`
	PageSize int    `json:"pageSize,omitempty" jsonschema:"maximum number of articles to return, 1-100 (optional)"`
}

// SearchInput controls an article search.
type SearchInput struct {
	Query    string `json:"query" jsonschema:"search keywords or phrase"`
	Language string `json:"language,omitempty" jsonschema:"ISO 639-1 two-letter language code, e.g. en (optional)"`
	SortBy   string `json:"sortBy,omitempty" jsonschema:"sort order: relevancy, popularity, or publishedAt (optional)"`
	PageSize int    `json:"pageSize,omitempty" jsonschema:"maximum number of articles to return, 1-100 (optional)"`
}

// --- Tool handlers ---

func (s *service) top(ctx context.Context, _ *mcp.CallToolRequest, in TopInput) (*mcp.CallToolResult, server.ListResult[Article], error) {
	out, err := s.TopHeadlines(ctx, in.Country, in.Category, in.Query, in.PageSize)
	return nil, server.List(out), err
}

func (s *service) search(ctx context.Context, _ *mcp.CallToolRequest, in SearchInput) (*mcp.CallToolResult, server.ListResult[Article], error) {
	out, err := s.Search(ctx, in.Query, in.Language, in.SortBy, in.PageSize)
	return nil, server.List(out), err
}
