# Configuration

All configuration is read from the environment.

| Variable        | Required | Description                                                   |
| --------------- | :------: | ------------------------------------------------------------- |
| `NEWS_API_KEY`  |   yes    | News provider API key.                                        |
| `NEWS_BASE_URL` |    no    | Provider REST base URL (default `https://newsapi.org/v2`).    |
| `NEWS_TOOLSETS` |    no    | Comma-separated toolset names to enable, or `all` (default).  |
| `NEWS_READONLY` |    no    | `true` to expose only read-only tools.                        |
