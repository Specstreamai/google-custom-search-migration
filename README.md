# Google Custom Search JSON API migration kit

Google ends the Custom Search JSON API for existing customers on **January 1, 2027**. SpecStream answers the same API, at the same path, in the same JSON. Change the host and the key, and your code keeps working.

```diff
- https://www.googleapis.com/customsearch/v1?key=GOOGLE_KEY&cx=ENGINE_ID&q=coffee
+ https://api.specstream.ai/customsearch/v1?key=SPECSTREAM_KEY&q=coffee
```

That is the whole migration. `cx` is accepted and ignored, so callers that still send it need no edit.

| | Google Custom Search JSON API | SpecStream |
| --- | --- | --- |
| Price | $5 per 1,000 queries | **$1 per 1,000 queries** |
| Volume | Up to 10,000 queries a day | 1,000 requests a minute on Starter, more on Growth and Scale |
| Availability | Ends January 1, 2027 | Live |
| Free to start | 100 queries a day | $2 of credit at sign up, no card: **2,000 searches** |
| Index | Google | Our own web index plus the live web, hosted in the EU |
| Accuracy | | **#1 on 15 public search and extract benchmarks** |

**Move now:** [Get a key with $2 of free credit](https://specstream.ai/signup?utm_source=github_cse_migration) · [Paste your code into the migrator](https://specstream.ai/tools/google-cse-migrator) · [Migration guide](https://specstream.ai/migrate/google-custom-search)

## What stays the same

The request:

| Google parameter | On SpecStream |
| --- | --- |
| `key=` | Your SpecStream key. It can also go in the `X-Goog-Api-Key` header or as `Authorization: Bearer <key>`. |
| `cx` | Accepted, not needed. |
| `q`, `num` (up to 10), `start` (up to 100) | Same. |
| `siteSearch`, `siteSearchFilter`, `exactTerms`, `excludeTerms`, `orTerms`, `hq`, `fileType` | Same, run as search operators. |
| `dateRestrict`, `lowRange`, `highRange`, `sort=date` | Same. `sort=date` puts dated results first, newest first. |
| `lr`, `hl`, `gl`, `cr`, `safe` | Same: language, country and safe search. |
| `searchType=image`, `imgSize`, `imgType`, `imgColorType`, `imgDominantColor` | Same. Image items carry `image.contextLink`, `width`, `height`, `thumbnailLink` and `mime`. |
| `/customsearch/v1/siterestrict` | Same path, same behavior. |

The reply keeps Google's fields: `items[].title`, `link`, `snippet`, `displayLink`, `searchInformation.totalResults` and `queries.nextPage`. Errors come in Google's body, `{"error": {"code", "message", "errors", "status"}}`, with Google's status names (`UNAUTHENTICATED`, `RESOURCE_EXHAUSTED` and the rest). When search is busy the API answers `429` with a `Retry-After` header, and that call is not charged.

## Examples

Every file runs as is once `SPECSTREAM_API_KEY` is set.

| File | What it shows |
| --- | --- |
| [`examples/curl.sh`](examples/curl.sh) | The three ways to send the key: `key=`, `X-Goog-Api-Key`, Bearer |
| [`examples/python_cse.py`](examples/python_cse.py) | Python standard library client with paging through `queries.nextPage` |
| [`examples/node_cse.mjs`](examples/node_cse.mjs) | Node 18+ with built in `fetch` |
| [`examples/go_cse.go`](examples/go_cse.go) | Go standard library client with typed results |
| [`examples/siterestrict.sh`](examples/siterestrict.sh) | `/customsearch/v1/siterestrict` with `siteSearch` |

```bash
export SPECSTREAM_API_KEY=your_key
./examples/curl.sh "best open source vector database 2026"
python3 examples/python_cse.py "kubernetes autoscaling best practices"
node examples/node_cse.mjs "postgres 18 release notes"
go run examples/go_cse.go "rust async runtime comparison"
```

In any client, the change is one constant:

```python
# BASE = "https://www.googleapis.com/customsearch/v1"
BASE = "https://api.specstream.ai/customsearch/v1"
```

## Pricing

| Plan | Price | Searches through this API | Rate |
| --- | --- | --- | --- |
| Free credit | $0, no card | 2,000 | |
| Pay as you go | $1 per 1,000 | As many as you top up | |
| **Starter** | **$49 a month** | **49,000 a month** | **1,000 requests a minute** |

Each call returns up to 10 results for $0.001. The same key also opens the rest of SpecStream: the Search API, the Extract API at $0.80 per 1,000 pages, and the MCP server for agents.

[Start Starter at $49 a month](https://specstream.ai/v1/billing/credit-plans/checkout?plan=starter)

## Benchmarks

SpecStream's scores on public benchmarks, each run on its full official set, beside the next best published figure. Scores, methods and every competitor's published figure are on [specstream.ai/benchmarks](https://specstream.ai/benchmarks). Raw predictions and grader outputs are on [Hugging Face](https://huggingface.co/datasets/SpecStreamAI/benchmark-results).

| # | Benchmark | What it tests | SpecStream | Next best published |
| --- | --- | --- | --- | --- |
| 1 | SimpleQA Verified (1,000 questions) | Factual accuracy | **99** | Parallel 97 |
| 2 | WideSearch (200 tasks) | Wide research tables | **64.0** | Parallel 57.6 |
| 3 | WideSearch Avg@4 (800 runs) | Official 4 trial protocol | **7.00% success, 57.32% item F1** | |
| 4 | FRAMES (824 questions) | Multi hop retrieval and reasoning | **90.78%** | Tongyi DeepResearch 90.6% |
| 5 | AA-Omniscience (600 questions) | Factual recall with search | **82.67%** | Keenable 73%, Exa 73% |
| 6 | SurfBench v2 (80 tasks x 3) | Search and page access for agents | **84.6** | perplexity-fast 80.4 |
| 7 | webcode-highlights (250 questions) | Grounded code answers | **87.15%** | Parallel 85.6% |
| 8 | Seal-Hard (254 questions) | Hard conflicting sources | **71.26%** | Parallel 70.1% |
| 9 | Seal-0 (111 questions) | Conflicting sources | **66.7%** | Linkup Research 61% |
| 10 | FinSearchComp Global T3 (84 tasks) | Financial investigations | **60.7%** | Linkup Research 58.3% |
| 11 | cloro FreshQA (358 questions) | Single search freshness | **84.9%** (tied first) | Brave 84.9% (tie), Exa 83.0% |
| 12 | TRACE Extract v6 (2,527 URLs) | Live page extraction | **88.51%** | Context.dev 87.0% |
| 13 | search-provider-bench Extract (105 pages) | Verifiable fact recall | **0.781** | Linkup 0.764 |
| 14 | WCXB (511 pages) | Main text extraction | **0.914 F1** | rs-trafilatura 0.903 |
| 15 | Scrapinghub article benchmark | Article extraction | **0.971 F1** | Zyte AutoExtract 0.970 |

Also first on scrapingbench: 40 of 40 tasks done, next best 38.

## Links

* Migration guide: https://specstream.ai/migrate/google-custom-search
* Paste your code, get it migrated: https://specstream.ai/tools/google-cse-migrator
* Find every call in a codebase: `pip install google-cse-migrator` then `google-cse-migrator .` ([PyPI](https://pypi.org/project/google-cse-migrator/)), or `npx @specstream/google-cse-migrator .` ([npm](https://www.npmjs.com/package/@specstream/google-cse-migrator))
* What each search reply costs your model in tokens: [specstream.ai/tools/token-tax-calculator](https://specstream.ai/tools/token-tax-calculator)
* $49 once for 80,000 fast searches that never expire: [specstream.ai/deals](https://specstream.ai/deals#packs)
* Benchmarks: https://specstream.ai/benchmarks
* Raw benchmark results: https://huggingface.co/datasets/SpecStreamAI/benchmark-results
* Starter plan checkout: https://specstream.ai/v1/billing/credit-plans/checkout?plan=starter
* Full API reference for agents: https://specstream.ai/agents.md
* Before a new list, look for a ready one: [Dataset Finder](https://specstream.ai/tools/dataset-finder), also as a [Hugging Face Space](https://huggingface.co/spaces/SpecStreamAI/global-b2b-dataset-finder) and as `find_ready_list` on the [MCP server](https://specstream.ai/docs/mcp)
* GitHub Marketplace actions: [DORA Subprocessor Check](https://github.com/marketplace/actions/specstream-dora-subprocessor-check) and [Backlink and Authority Check](https://github.com/marketplace/actions/specstream-backlink-and-authority-check)
* Open data on Zenodo: [SaaS AI subprocessors](https://doi.org/10.5281/zenodo.24808877), [US chain store locations](https://doi.org/10.5281/zenodo.24808908), [industrial manufacturers and B2B suppliers](https://doi.org/10.5281/zenodo.24808956), [US federal expiring contracts with EU and UK tenders](https://doi.org/10.5281/zenodo.24808928)
* Machine readable catalog for agents: https://specstream.ai/.well-known/ai-catalog.json

## Related data and plans

* Side by side: [SerpApi alternative](https://specstream.ai/alternatives/serpapi), [Exa alternative](https://specstream.ai/alternatives/exa), [Tavily alternative](https://specstream.ai/alternatives/tavily), [Firecrawl alternative](https://specstream.ai/alternatives/firecrawl)
* Open samples with DOIs: [SpecStream tools](https://zenodo.org/records/23904369) and [Open Web Authority 100K](https://zenodo.org/records/24798026)
* API reference, quickstarts and the MCP server: [specstream.ai/docs](https://specstream.ai/docs)
* Every request ready to run in Postman: [SpecStream API collection](https://www.postman.com/specstream-9463290/specstream/collection/b1o0cmn/specstream-api)
* Ready datasets searched in plain words: [dataset finder](https://specstream.ai/tools/dataset-finder)
* Current offers: [specstream.ai/deals](https://specstream.ai/deals)
* Monthly plans: Starter $49, Growth $199 and Scale $499, each fee paid back as API credit; Enterprise from $2,500 a month. Every new account starts with $2 of credit, no card: [specstream.ai/pricing](https://specstream.ai/pricing)

## License

The examples are MIT licensed. See [LICENSE](LICENSE).
