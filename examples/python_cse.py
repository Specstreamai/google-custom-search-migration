"""Google Custom Search JSON API client moved to SpecStream.

Only BASE changes. The reply keeps Google's shape: items[].title, link, snippet,
displayLink, searchInformation.totalResults and queries.nextPage.

    export SPECSTREAM_API_KEY=...
    python3 python_cse.py "kubernetes autoscaling best practices"
"""

import json
import os
import sys
import urllib.error
import urllib.parse
import urllib.request

# Before: BASE = "https://www.googleapis.com/customsearch/v1"
BASE = "https://api.specstream.ai/customsearch/v1"


def search(query: str, key: str, start: int = 1, num: int = 10, **params: str) -> dict:
    """One Custom Search call. cx is accepted and ignored, so old callers keep working."""
    args = {"key": key, "q": query, "start": start, "num": num, **params}
    url = f"{BASE}?{urllib.parse.urlencode(args)}"
    try:
        with urllib.request.urlopen(url, timeout=30) as resp:
            return json.load(resp)
    except urllib.error.HTTPError as err:
        # Errors come in Google's body: {"error": {"code", "message", "status"}}.
        body = json.load(err)
        raise SystemExit(f"{err.code} {body['error']['status']}: {body['error']['message']}")


def search_pages(query: str, key: str, pages: int = 3):
    """Follow queries.nextPage the way Google clients do, up to result 100."""
    start = 1
    for _ in range(pages):
        page = search(query, key, start=start)
        yield from page.get("items", [])
        nxt = page.get("queries", {}).get("nextPage")
        if not nxt:
            return
        start = nxt[0]["startIndex"]


def main() -> None:
    key = os.environ.get("SPECSTREAM_API_KEY")
    if not key:
        raise SystemExit("Set SPECSTREAM_API_KEY (get one at https://specstream.ai/signup)")
    query = " ".join(sys.argv[1:]) or "best open source vector database 2026"
    for i, item in enumerate(search_pages(query, key, pages=2), 1):
        print(f"{i:>2}. {item['title']}\n    {item['link']}\n    {item.get('snippet', '')}\n")


if __name__ == "__main__":
    main()
