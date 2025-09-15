#!/bin/bash
set -e

echo "Regenerating OpenAPI code..."
openapi-generator-cli generate \
  -i pkg/api/swagger.yaml \
  -g go \
  -o pkg/api/gen

echo "✅ OpenAPI code regenerated. Wrapper packages remain untouched."
