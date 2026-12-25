// ADR-0007's cached reads: what Today and the Log screen need to open mid-workout without signal.
const cachedPaths = [
  /^api\/v1\/workouts\/[^/]+$/,
  /^api\/v1\/exercises$/,
  /^api\/v1\/exercises\/[^/]+$/,
  /^api\/v1\/exercises\/[^/]+\/prefill$/,
  /^api\/v1\/profile$/,
  /^api\/v1\/analytics\/dashboard$/,
];

// The path below the service worker's scope, or null for a URL outside this installation.
function pathIn(url: URL, scope: string): string | null {
  const base = new URL(scope);
  if (url.origin !== base.origin || !url.pathname.startsWith(base.pathname))
    return null;
  return url.pathname.slice(base.pathname.length);
}

// Writes never touch the cache: they go only through the outbox (ADR-0007).
export function cachedRead(method: string, url: URL, scope: string): boolean {
  const path = pathIn(url, scope);
  return (
    method === "GET" &&
    path !== null &&
    // It shares its path, and so its cache key, with the list Today reads.
    !url.searchParams.has("include_archived") &&
    cachedPaths.some((p) => p.test(path))
  );
}

// One answer per path: the prefill and the dashboard carry the device's as_of (R3-17).
export function cacheKey(url: URL): string {
  return url.origin + url.pathname;
}

export function appNavigation(url: URL, scope: string): boolean {
  const path = pathIn(url, scope);
  return path !== null && !/^(api\/|healthz$)/.test(path);
}

// shared/api/client.ts reads the header.
export function markCached(response: Response): Response {
  const headers = new Headers(response.headers);
  headers.set("X-WTrain-Cached", "true");
  return new Response(response.body, { status: response.status, headers });
}
