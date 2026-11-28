#!/usr/bin/env bash
set -euo pipefail

# Fetches an updated OpenAPI specification from an Open WebUI server or URL,
# validates the JSON structure, regenerates Go schema types + client aliases,
# and runs the OpenAPI endpoint coverage check.
#
# Usage:
#   ./scripts/update-spec.sh [URL_OR_FILE]
#   OPENWEBUI_URL=http://localhost:8080 ./scripts/update-spec.sh

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "${ROOT_DIR}"

SOURCE="${1:-${OPENWEBUI_URL:-http://localhost:8080}/openapi.json}"
TMP_SPEC="$(mktemp "${TMPDIR:-/tmp}/openapi.XXXXXX.json")"
trap 'rm -f "${TMP_SPEC}"' EXIT

if [[ "${SOURCE}" =~ ^https?:// ]]; then
  echo "==> Downloading OpenAPI spec from ${SOURCE} ..."
  curl -fsSL --retry 2 --max-time 30 "${SOURCE}" -o "${TMP_SPEC}"
else
  echo "==> Copying OpenAPI spec from ${SOURCE} ..."
  cp "${SOURCE}" "${TMP_SPEC}"
fi

echo "==> Validating OpenAPI 3.x specification ..."
python3 - "${TMP_SPEC}" <<'PY'
import json, sys

path = sys.argv[1]
with open(path, "r", encoding="utf-8") as f:
    spec = json.load(f)

openapi_ver = spec.get("openapi", "")
if not openapi_ver.startswith("3."):
    raise SystemExit(f"error: expected OpenAPI 3.x document, got openapi={openapi_ver!r}")

paths = spec.get("paths") or {}
schemas = (spec.get("components") or {}).get("schemas") or {}
ops = sum(
    1
    for methods in paths.values()
    for m in methods
    if m.lower() in {"get", "post", "put", "delete", "patch", "head", "options"}
)
print(f"    OpenAPI {openapi_ver} | {len(paths)} paths | {ops} operations | {len(schemas)} schemas")

# Format deterministically so git diffs stay readable.
with open("openapi.json", "w", encoding="utf-8") as out:
    json.dump(spec, out, indent=2, ensure_ascii=False)
    out.write("\n")
PY

echo "==> Regenerating Go schema types and client aliases ..."
go run ./cmd/gentypes

echo "==> Checking SDK endpoint coverage against updated spec ..."
go test -v -run TestOpenAPIFullEndpointCoverageAndPublicSignatures ./client

echo "==> Spec update complete."
