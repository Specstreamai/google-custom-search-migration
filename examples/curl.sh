#!/usr/bin/env bash
# Google Custom Search JSON API call, moved to SpecStream by changing the host.
# Before: https://www.googleapis.com/customsearch/v1?key=GOOGLE_KEY&cx=ENGINE_ID&q=...
# After:  https://api.specstream.ai/customsearch/v1?key=SPECSTREAM_KEY&q=...
set -euo pipefail

: "${SPECSTREAM_API_KEY:?Set SPECSTREAM_API_KEY (get one at https://specstream.ai/signup)}"
QUERY="${1:-best open source vector database 2026}"

# 1. Key in the query string, exactly like Google.
curl -sS -G "https://api.specstream.ai/customsearch/v1" \
  --data-urlencode "key=${SPECSTREAM_API_KEY}" \
  --data-urlencode "q=${QUERY}" \
  --data-urlencode "num=10" \
  --data-urlencode "start=1"
echo

# 2. Key in the X-Goog-Api-Key header, as the Google client libraries send it.
curl -sS -G "https://api.specstream.ai/customsearch/v1" \
  -H "X-Goog-Api-Key: ${SPECSTREAM_API_KEY}" \
  --data-urlencode "q=${QUERY}"
echo

# 3. Key as a Bearer token.
curl -sS -G "https://api.specstream.ai/customsearch/v1" \
  -H "Authorization: Bearer ${SPECSTREAM_API_KEY}" \
  --data-urlencode "q=${QUERY}" \
  --data-urlencode "dateRestrict=m6"
echo
