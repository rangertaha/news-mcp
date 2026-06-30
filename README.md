# news-mcp

[![CI](https://github.com/rangertaha/news-mcp/actions/workflows/ci.yml/badge.svg)](https://github.com/rangertaha/news-mcp/actions/workflows/ci.yml)
[![Status: under construction](https://img.shields.io/badge/status-under%20construction-orange)](#-under-construction)

<div align="center">

## 🚧 &nbsp; UNDER CONSTRUCTION &nbsp; 🚧

**This server is an early scaffold — a work in progress.**

It runs over stdio with **one read-only toolset** wired end-to-end.<br>
More toolsets are on the way (see the **TODO** list below).<br>
APIs, configuration, and tool names may still change.

</div>

---

A [Model Context Protocol](https://modelcontextprotocol.io) (MCP) server, written
in Go, that exposes a **news** provider (NewsAPI by default) as tools an LLM
client (Claude Desktop/Code, Cursor, and others) can call.

## Features

- **Typed tools with schemas**: every tool has an auto-generated JSON Schema for
  its input and output, inferred from Go structs, with per-field descriptions.
- **Read-only switch**: `NEWS_READONLY=true` hides every mutating tool.
- **Toolset filtering**: enable only the areas you need with `NEWS_TOOLSETS`.
- **Built on the official SDK**: uses [`modelcontextprotocol/go-sdk`](https://github.com/modelcontextprotocol/go-sdk) (v1).

## Install

```sh
go install github.com/rangertaha/news-mcp/cmd/news@latest
```

Or build from source:

```sh
git clone https://github.com/rangertaha/news-mcp
cd news-mcp
make build        # produces ./bin/news
```

## CLI

```sh
news mcp      # run the MCP server over stdio (default when no subcommand given)
news test     # verify connectivity and credentials
```

## Configuration

All configuration is read from the environment.

| Variable        | Required | Description                                                   |
| --------------- | :------: | ------------------------------------------------------------- |
| `NEWS_API_KEY`  |   yes    | News provider API key (NewsAPI: https://newsapi.org/register). |
| `NEWS_BASE_URL` |    no    | Provider REST base URL (default `https://newsapi.org/v2`).     |
| `NEWS_TOOLSETS` |    no    | Comma-separated toolset names to enable, or `all` (default).   |
| `NEWS_READONLY` |    no    | `true` to expose only read-only tools.                         |

### Use with Claude Code

```sh
claude mcp add news --env NEWS_API_KEY=... -- news mcp
```

## Toolsets

| Toolset     | Covers                                                  |
| ----------- | ------------------------------------------------------- |
| `headlines` | top headlines (`headlines_top`) and article search (`headlines_search`) |

### TODO toolsets

- `sources` — list available outlets/sources and filter by category/country/language.

## License

MIT — see [LICENSE](LICENSE).
