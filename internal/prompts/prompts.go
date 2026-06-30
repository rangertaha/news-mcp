// SPDX-License-Identifier: MIT

// Package prompts registers MCP prompts: user-invoked, parameterized templates
// that clients surface as slash commands. Each prompt encodes a multi-step
// workflow by guiding the model to call the right tools in order.
package prompts

import (
	"fmt"

	"github.com/rangertaha/news-mcp/internal/server"
)

// Register adds the built-in workflow prompts to the server.
func Register(s *server.Server) {
	s.AddPrompt(
		"brief_me",
		"Build a short news brief on a topic: search recent articles and summarize the key developments.",
		[]server.PromptArg{
			{Name: "topic", Description: "subject to brief on", Required: true},
		},
		func(a map[string]string) string {
			return fmt.Sprintf(`Build a news brief on "%s".

Steps:
1. Call headlines_search (query="%s", sortBy="publishedAt") to pull the most recent coverage.
2. Group the articles into 3-5 themes; for each, give a one-sentence summary and cite the outlet(s).
3. Close with a 2-3 sentence "bottom line" on where the story stands.`,
				a["topic"], a["topic"])
		},
	)
}
