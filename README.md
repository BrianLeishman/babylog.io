# BabyLog

A baby tracking service designed to be used through AI assistants. There is no app UI for data entry. You tell your AI about feedings and diaper changes, and it handles the rest.

The core idea: the MCP server is the product. Claude, ChatGPT, or any MCP-compatible client acts as the interface. The AI processes natural language, and BabyLog stores the data.

## How It Works

Connect the BabyLog MCP server to your AI assistant. Then just talk to it normally:

- "She just nursed on the left side for 15 minutes"
- "Diaper change — poop and pee"
- "How many feedings today?"
- "Show me yesterday's diaper changes"

The AI logs feedings and diaper changes through the MCP server. When you want to see your data, just ask — daily summaries, counts, whatever you need.

## What Gets Tracked

**Feedings** — breastfeeding sessions with side (left/right), start time, end time, and optional notes.

**Diaper changes** — type (poop, pee, or both), timestamp, and optional notes.

That's it. No manual data entry forms. The AI handles the interaction, the server stores structured data.

## Stack

- **Frontend**: Hugo + Bootstrap 5.3 (SCSS via Dart Sass) + TypeScript (esbuild)
- **API**: Pure Go HTTP server, deployed to AWS Lambda behind API Gateway
- **MCP Server**: Go, `mark3labs/mcp-go`, Streamable HTTP transport, deployed to Lambda
- **Database**: DynamoDB
- **Auth**: AWS Cognito (email/password and Google sign-in)
- **Hosting**: S3 + CloudFront with KVS-based blue-green deploys

## Project Structure

```
site/          Hugo frontend (layouts, SCSS, TypeScript, content)
go/cmd/        CLI tools (esbuild compiler, hugo dev server, deploy)
go/lambda/api/ REST API (Lambda + API Gateway)
go/lambda/mcp/ MCP server (Lambda)
go/dynamo/     DynamoDB helpers
```

See `AGENTS.md` for the full development guide.

## Prerequisites

- Go 1.22+
- Hugo (extended edition)
- Dart Sass
- Node.js + pnpm
- AWS CLI (configured)

## Development

```bash
# Install frontend dependencies
cd site && pnpm install && cd ..

# Start dev server (esbuild watch + Hugo server)
go run ./go/cmd/hugo-server

# Run API locally (port 8080)
go run ./go/lambda/api

# Run MCP server locally (port 8088)
go run ./go/lambda/mcp
```

## Deploy

```bash
# Deploy everything
pnpm deploy:all

# Or individually:
pnpm deploy:api
pnpm deploy:mcp
pnpm deploy:site
```

## Authentication

Users create an account through AWS Cognito with email/password or Google sign-in. The MCP server and API require a valid bearer token for all operations. Each user's data is isolated.

## MCP Server

The server implements the MCP 2025-06-18 specification using Streamable HTTP transport. It exposes tools for logging feedings and diaper changes, plus querying historical data. See `AGENTS.md` for detailed guidance on how AI agents should interact with the server.

## License

MIT
