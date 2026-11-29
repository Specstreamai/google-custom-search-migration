// Google Custom Search JSON API client moved to SpecStream. Node 18+ (built in fetch).
//
//   export SPECSTREAM_API_KEY=...
//   node node_cse.mjs "kubernetes autoscaling best practices"

// Before: const BASE = 'https://www.googleapis.com/customsearch/v1';
const BASE = 'https://api.specstream.ai/customsearch/v1';

const key = process.env.SPECSTREAM_API_KEY;
if (!key) {
  console.error('Set SPECSTREAM_API_KEY (get one at https://specstream.ai/signup)');
  process.exit(1);
}

export async function search(q, { start = 1, num = 10, ...params } = {}) {
  const url = new URL(BASE);
  url.search = new URLSearchParams({ q, start: String(start), num: String(num), ...params });
  // The key can also go in ?key= or as Authorization: Bearer.
  const res = await fetch(url, { headers: { 'X-Goog-Api-Key': key } });
  const body = await res.json();
  if (!res.ok) {
    throw new Error(`${res.status} ${body.error?.status}: ${body.error?.message}`);
  }
  return body;
}

const query = process.argv.slice(2).join(' ') || 'best open source vector database 2026';
const page = await search(query, { dateRestrict: 'y1' });
console.log(`About ${page.searchInformation?.totalResults} results`);
for (const [i, item] of (page.items ?? []).entries()) {
  console.log(`${String(i + 1).padStart(2)}. ${item.title}\n    ${item.link}\n    ${item.snippet ?? ''}\n`);
}
