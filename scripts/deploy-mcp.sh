#!/usr/bin/env bash
set -euo pipefail
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags='-w -s' -o /tmp/babylog-mcp ./go/lambda/mcp/
cp /tmp/babylog-mcp /tmp/bootstrap
(cd /tmp && zip -r9q babylog-mcp.zip bootstrap)
aws --no-cli-pager lambda update-function-code --function-name babylog-mcp --zip-file fileb:///tmp/babylog-mcp.zip
