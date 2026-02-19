# BabyLog — Development Guide

This document is the canonical reference for how BabyLog is built. It covers architecture, patterns, and conventions across the entire stack. AI agents working on this codebase should follow the patterns described here.

## Project Overview

BabyLog is a baby tracking service for logging feedings (breastfeeding sessions) and diaper changes. There is no app UI for data entry — users interact through AI assistants via the MCP server. The web frontend is for account management, dashboards, and settings.

**Philosophy:** Minimal dependencies. Pure Bootstrap, pure Go, pure TypeScript. Every technology choice should be idiomatic to the tool itself — no unnecessary abstractions, wrappers, or frameworks.

**AWS Profile:** All AWS operations use `AWS_PROFILE=babylog`. Set this in your shell or prefix commands with it. Never use the default profile — that points to a different account.

## Directory Structure

```
babylog.io/
├── site/                        # Hugo frontend
│   ├── config/_default/
│   │   └── hugo.toml
│   ├── assets/
│   │   ├── scss/
│   │   │   ├── main.scss        # Imports variables → Bootstrap → custom styles
│   │   │   └── _variables.scss  # Bootstrap variable overrides
│   │   └── js/                  # esbuild output (gitignored)
│   ├── content/
│   ├── layouts/
│   │   └── _default/
│   │       └── baseof.html
│   ├── static/
│   ├── ts/                      # TypeScript source
│   │   └── index.ts
│   ├── package.json
│   └── tsconfig.json
├── go/
│   ├── cmd/
│   │   ├── compile-ts/          # esbuild Go wrapper
│   │   ├── hugo-server/         # Dev server (esbuild watch + hugo)
│   │   └── deploy-site/         # Hugo build → S3 → CloudFront KVS
│   ├── lambda/
│   │   ├── api/                 # REST API
│   │   │   └── main.go
│   │   └── mcp/                 # MCP server
│   │       ├── main.go
│   │       ├── oauth.go
│   │       ├── auth/
│   │       │   └── auth.go
│   │       └── tools/
│   │           ├── register.go
│   │           ├── helpers.go
│   │           ├── feeding.go
│   │           ├── diaper.go
│   │           ├── patch.go
│   │           ├── context.go
│   │           ├── profile.go
│   │           └── time.go
│   └── dynamo/                  # DynamoDB helpers
├── go.mod
├── go.sum
├── AGENTS.md
└── README.md
```

## Frontend

### Hugo

The site is a Hugo static site. It should look like a Bootstrap documentation example — clean, standard, nothing fancy.

### Bootstrap SCSS

Bootstrap 5.3 is installed via npm and compiled through Hugo's Dart Sass asset pipeline.

**Variables-first customization.** Custom variables are imported _before_ Bootstrap's SCSS source so Bootstrap uses our values throughout its compilation. This is how Bootstrap is meant to be customized — via its variable system, not CSS overrides.

The current theme is default Bootstrap blue. The `_variables.scss` file is minimal for now.

Hugo makes `node_modules` accessible to SCSS by mounting it in `hugo.toml`:

```toml
[[module.mounts]]
source = "node_modules"
target = "assets/node_modules"
```

### TypeScript

TypeScript is compiled using the Go esbuild API — not the esbuild CLI.

The build tool lives at `go/cmd/compile-ts/`. The dev server at `go/cmd/hugo-server/` runs esbuild in watch mode and then starts Hugo. Both rebuild on file changes.

All assets are fingerprinted for cache busting and include SRI integrity attributes.

## API

### Handler Pattern

The API is a pure Go HTTP server. No frameworks — no gin, no chi, no echo.

### Dual-Mode Entry Point

The API runs as a Lambda function in production or as a local HTTP server in development.

Lambda events are API Gateway proxy requests. The handler converts them to standard `http.Request`/`http.ResponseWriter` via `httpadapter`.

## MCP Server

The MCP server uses `mark3labs/mcp-go` with Streamable HTTP transport (per the 2025-06-18 MCP specification). SSE is not supported.

### Tool Registration

Tools are registered using a Spec pattern:

```go
tools.Register(func(s *tools.Spec) {
    s.Define("log_feeding",
        mcp.WithDescription("Log a breastfeeding session"),
        mcp.WithString("side", mcp.Description("left or right"), mcp.Required()),
        // ...
    )
    s.Handler(func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
        // Parse input, write to DynamoDB, return confirmation
    })
})
```

Each tool definition lives in its own file under `tools/` — `feeding.go`, `diaper.go`, `patch.go`.

### Authentication

The MCP server extracts the Bearer token from the Authorization header, verifies it against Cognito, and stores the authenticated user in context. All tool handlers can access the user from context.

## Database

DynamoDB. Single-table design (`babylog` table).

- Partition key: `uid`
- Sort key: `type#xid` composite key
- All data isolated per user — no cross-user queries

DynamoDB helpers live in `go/dynamo/`.

## Data Model

BabyLog tracks two things:

**Feedings** — breastfeeding sessions with side (left/right), start time, end time, and optional notes.

**Diaper changes** — type (poop, pee, or both), timestamp, and optional notes.

All entries are timestamped with `createdAt`.

## Authentication

AWS Cognito user pool with Google sign-in. No custom auth system.

- Users authenticate via Cognito hosted UI or Google OAuth
- API and MCP both validate Cognito JWT bearer tokens or API keys
- Each user's data is isolated — you can only access your own entries
- Never expose or echo auth tokens in responses

## Deployment

### Lambda Functions

All Lambda functions follow the same build and deploy pattern:

```bash
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags="-w -s" -o bootstrap
zip -r9q lambda.zip bootstrap
aws lambda update-function-code --function-name <name> --zip-file fileb://lambda.zip
```

Deploy scripts live in `scripts/`.

### Hugo Site

The site deploys to S3 and is served via CloudFront.

## Agent Behavior

This section is for AI agents (Claude, ChatGPT, etc.) that interact with the BabyLog MCP server on behalf of a user.

### Architecture

The MCP server stores structured data. The AI does the thinking. The server is the database. You are the application.

### Logging Feedings

When a user mentions a feeding:
- Ask which side (left or right) if not specified
- Use `get_current_time` to get an accurate timestamp
- Log immediately with `log_feeding`
- Confirm: "Logged feeding: left side at 2:30 PM (15 min)"

### Logging Diaper Changes

When a user mentions a diaper change:
- Determine the type: poop, pee, or both
- Log immediately with `log_diaper`
- Confirm: "Logged diaper change: poop at 3:15 PM"

### Querying and Reporting

**Daily summaries** show feeding count (left/right breakdown), total feeding time, and diaper count (by type).

**Be honest about gaps.** If nothing was logged for a period, say so.

### General Behavior

- Log immediately when the user provides information. Don't ask "would you like me to log that?" — just do it and confirm.
- Batch multiple tool calls when logging feeding + diaper in one message.
- Don't lecture about baby care unless asked.

### Protocol Notes

Streamable HTTP transport (2025-06-18 MCP specification). SSE is not supported.

Tool calls should be idempotent where possible.

All tools require authentication via bearer token. Never expose or echo auth tokens.
