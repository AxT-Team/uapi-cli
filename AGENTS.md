# AGENTS.md — uapi-cli

This file tells AI coding agents how to use the **official UAPI CLI** for
the [uapis.cn](https://uapis.cn) public API platform.

## What this package is

A Go-implemented, LLM-first command-line client for UAPI, distributed via npm
using the optional-dependency pattern (only the native binary for the current
platform is downloaded at install time). It embeds a prebuilt OpenAPI spec
index directly in the binary for zero-latency startup.

```bash
# One-shot via npx
npx uapi-cli discover weather

# Or install globally
npm i -g uapi-cli
uapi call get-misc-weather --set city=上海
```

## Common commands

The CLI exposes four subcommands: `discover`, `tags`, `schema`, and `call`.

```bash
# Discover endpoints by keyword, tag, or HTTP method
uapi discover weather
uapi discover --tag Misc --limit 20

# List all API tags in the embedded OpenAPI index
uapi tags

# Inspect parameters, body fields, and response schemas for one operation
uapi schema post-image-ocr
uapi schema post-image-ocr --format pretty

# Dry-run to inspect the normalized HTTP request without sending it
uapi call get-misc-weather --set city=上海 --dry-run

# Execute an operation (auto-routing fields with --set, or explicitly via
# --path / --query / --body / --header / --file / --json / --json-file / --stdin-json)
uapi call get-misc-weather --set city=上海
uapi call post-image-ocr --file file=./demo.png --body image_name=demo.png --body need_location=false
uapi call get-image-bing-daily --query resolution=1080 --out ./bing.jpg

# Output formats: auto (default: pretty on TTY, llm on non-TTY), llm, pretty, json, raw
uapi call get-network-myip --format json
uapi call get-network-myip --format raw
```

## Authentication

- Many UAPI endpoints work anonymously (free endpoints or monthly visitor
  quota).
- To authenticate with a UAPI Key, pass a flag or set an environment variable;
  the CLI sends `Authorization: Bearer <KEY>` automatically:

```bash
export UAPI_TOKEN=…           # UAPI_KEY is also accepted as a fallback
uapi call post-image-ocr --body url=https://uapis.cn/ocr-samples/bilingual-poetry-sample.png

# Or per-invocation (--api-key, --token, or --key)
uapi call post-image-ocr --api-key YOUR_UAPI_KEY --body url=https://uapis.cn/ocr-samples/bilingual-poetry-sample.png
```

## Errors

On HTTP or input errors, the CLI exits with status code `1`. In `llm` and
`json` formats, error responses are printed as a structured JSON envelope
containing `ok: false`, `error` (`code`, `status`, `message`, `details`,
`meta`), and actionable guidance when applicable.

## Rate limits and quota metadata

Response metadata headers (`X-Request-ID`, `Retry-After`, `RateLimit-Policy`,
`RateLimit`, credit/quota headers) are parsed into the response `meta` object
in `json` / `llm` output and summarized in `pretty` output.

## Discovery & embedded spec index

The operation catalog is compiled into the binary from the gzip-compressed
index at `uapi-cli/internal/specindex/index.gen.json.gz` (loaded via
`//go:embed` in `uapi-cli/internal/specindex/load.go`). The CLI does **not**
fetch or cache `https://uapis.cn/openapi.json` at runtime.

To refresh the embedded index from the latest OpenAPI spec and rebuild the
platform binaries:

```bash
cd uapi-cli
go run ./cmd/spec-index-gen -spec /path/to/openapi.json -out internal/specindex/index.gen.json.gz
go test ./...

cd ../uapi-cli-npm
npm run build:release
```

## Related repos

- MCP server: <https://github.com/AxT-Team/uapi-mcp> — same endpoints as MCP tools.
- Skills bundle: <https://github.com/AxT-Team/uapi-agent-skills>.
- Typed SDKs: `uapi-sdk-typescript`, `uapi-sdk-python`, `uapi-sdk-go`,
  `uapi-sdk-rust`, `uapi-sdk-java`, `uapi-sdk-csharp`, `uapi-sdk-cpp`,
  `uapi-sdk-php`.
