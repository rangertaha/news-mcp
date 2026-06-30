// SPDX-License-Identifier: MIT

// Package headlines exposes the news provider's headline and article-search
// endpoints (NewsAPI /top-headlines and /everything).
package headlines

import (
	"context"
	"fmt"
	"net/url"

	"github.com/rangertaha/news-mcp/internal/news"
)

// Name is the toolset name used for enable/disable filtering.
const Name = "headlines"

// service wraps the news clients for headline operations.
type service struct {
	c *news.Clients
}

// Source identifies the outlet an article came from.
type Source struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name,omitempty"`
}

// Article is a single news article, trimmed to the fields useful to an LLM.
type Article struct {
	Source      Source `json:"source"`
	Author      string `json:"author,omitempty"`
	Title       string `json:"title"`
	Description string `json:"description,omitempty"`
	URL         string `json:"url,omitempty"`
	PublishedAt string `json:"publishedAt,omitempty"`
	Content     string `json:"content,omitempty"`
}

// response is the NewsAPI envelope shared by both endpoints.
type response struct {
	Status       string    `json:"status"`
	TotalResults int       `json:"totalResults"`
	Articles     []Article `json:"articles"`
}

// TopHeadlines returns breaking headlines, optionally filtered by country,
// category, or a free-text query.
func (s *service) TopHeadlines(ctx context.Context, country, category, query string, pageSize int) ([]Article, error) {
	q := url.Values{}
	if country != "" {
		q.Set("country", country)
	}
	if category != "" {
		q.Set("category", category)
	}
	if query != "" {
		q.Set("q", query)
	}
	if pageSize > 0 {
		q.Set("pageSize", fmt.Sprintf("%d", pageSize))
	}
	var out response
	if err := s.c.API.GetJSON(ctx, "/top-headlines", q, &out); err != nil {
		return nil, err
	}
	return out.Articles, nil
}

// Search returns articles matching a query across the provider's full index.
func (s *service) Search(ctx context.Context, query, language, sortBy string, pageSize int) ([]Article, error) {
	q := url.Values{}
	q.Set("q", query)
	if language != "" {
		q.Set("language", language)
	}
	if sortBy != "" {
		q.Set("sortBy", sortBy)
	}
	if pageSize > 0 {
		q.Set("pageSize", fmt.Sprintf("%d", pageSize))
	}
	var out response
	if err := s.c.API.GetJSON(ctx, "/everything", q, &out); err != nil {
		return nil, err
	}
	return out.Articles, nil
}
