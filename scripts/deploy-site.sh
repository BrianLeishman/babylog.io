#!/usr/bin/env bash
set -euo pipefail
go run ./go/cmd/compile-ts
(cd site && hugo --minify)
aws --no-cli-pager s3 sync site/public/ s3://babylog.io/ --delete --exclude "demo.mp4"
aws --no-cli-pager cloudfront create-invalidation --distribution-id E1RM8WBWYBSS7Y --paths "/*"
