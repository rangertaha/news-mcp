# news-mcp

[![CI](https://github.com/rangertaha/news-mcp/actions/workflows/ci.yml/badge.svg)](https://github.com/rangertaha/news-mcp/actions/workflows/ci.yml)

An [MCP](https://modelcontextprotocol.io) server written in Go for news headlines and article search.
It uses [NewsAPI](https://newsapi.org) by default and runs over stdio so Claude Desktop,
Claude Code, Cursor and other MCP clients can call it.

This is an early version with one read-only toolset. Tool names and config may still change.

## Requirements

* [Go](https://go.dev/doc/install) to build from source
* A NewsAPI key, from https://newsapi.org/register

## Installation

```sh
go install github.com/rangertaha/news-mcp/cmd/news@latest
```

Or build from source, the binary ends up in `./bin/news`

```sh
git clone https://github.com/rangertaha/news-mcp
cd news-mcp
make build
```

## Configuration

Everything is read from the environment. For local development, copy `.env.example`
to `.env` and the server loads it on startup. Variables already set in the shell win.

| Variable        | Required | Description |
| --------------- | :------: | ----------- |
| `NEWS_API_KEY`  | yes | Provider API key |
| `NEWS_BASE_URL` | no  | Provider REST base URL (default `https://newsapi.org/v2`) |
| `NEWS_TOOLSETS` | no  | Comma-separated toolsets to enable, or `all` (default) |
| `NEWS_READONLY` | no  | `true` to expose only read-only tools |

## Usage

Check connectivity and the API key

```sh
news test
```

Run the MCP server over stdio (this is also what a bare `news` does)

```sh
news mcp
```

Add it to Claude Code

```sh
claude mcp add news --env NEWS_API_KEY=... -- news mcp
```

The repo also has a `.mcp.json` that runs the server with `go run`, so Claude Code
picks it up when opened in a checkout.

## Tools

| Toolset     | Tools |
| ----------- | ----- |
| `headlines` | `headlines_top` (top headlines by country, category or query), `headlines_search` (search all articles by query, language and sort order) |

There is one prompt, `brief_me`, which searches recent coverage of a topic and writes a short brief.

## TODO

* `sources` toolset: list news sources and filter by category, country or language

## License

[MIT](LICENSE)
