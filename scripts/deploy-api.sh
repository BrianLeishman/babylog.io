#!/usr/bin/env bash
set -euo pipefail
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags='-w -s' -o /tmp/babylog-api ./go/lambda/api/
cp /tmp/babylog-api /tmp/bootstrap
(cd /tmp && zip -r9q babylog-api.zip bootstrap)
aws --no-cli-pager lambda update-function-code --function-name babylog-api --zip-file fileb:///tmp/babylog-api.zip
