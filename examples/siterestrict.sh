#!/usr/bin/env bash
# Site restricted search: /customsearch/v1/siterestrict and siteSearch work as on Google.
set -euo pipefail

: "${SPECSTREAM_API_KEY:?Set SPECSTREAM_API_KEY (get one at https://specstream.ai/signup)}"
SITE="${1:-docs.python.org}"
QUERY="${2:-asyncio task groups}"

curl -sS -G "https://api.specstream.ai/customsearch/v1/siterestrict" \
  -H "X-Goog-Api-Key: ${SPECSTREAM_API_KEY}" \
  --data-urlencode "q=${QUERY}" \
  --data-urlencode "siteSearch=${SITE}" \
  --data-urlencode "siteSearchFilter=i" \
  --data-urlencode "num=10"
echo
