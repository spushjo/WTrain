import { clientsClaim } from "workbox-core";
import {
  cleanupOutdatedCaches,
  createHandlerBoundToURL,
  precacheAndRoute,
} from "workbox-precaching";
import { registerRoute } from "workbox-routing";
import { NetworkFirst } from "workbox-strategies";
import { appNavigation, cachedRead, cacheKey, markCached } from "./routes";

declare const self: ServiceWorkerGlobalScope;

// The shell, fonts and icons (ADR-0007); index.html is fetched through the server, base path set.
precacheAndRoute(self.__WB_MANIFEST);
cleanupOutdatedCaches();

// Online the owner sees the server's answer; only a failed request falls back to the last one.
registerRoute(
  ({ request, url }) =>
    cachedRead(request.method, url, self.registration.scope),
  new NetworkFirst({
    cacheName: "api",
    plugins: [
      {
        cacheKeyWillBeUsed: async ({ request }) =>
          cacheKey(new URL(request.url)),
        // Only a request without an answer gets here, which the page would otherwise not notice.
        cachedResponseWillBeUsed: async ({ cachedResponse }) =>
          cachedResponse ? markCached(cachedResponse) : null,
      },
    ],
  }),
);

registerRoute(
  ({ request, url }) =>
    request.mode === "navigate" && appNavigation(url, self.registration.scope),
  createHandlerBoundToURL("index.html"),
);

// The page asks for the takeover once no workout is open (update.ts); otherwise on next launch.
self.addEventListener("message", (event) => {
  if (event.data?.type === "SKIP_WAITING") void self.skipWaiting();
});

// The first install controls the open page at once, so its reads are cached for an offline relaunch.
clientsClaim();
