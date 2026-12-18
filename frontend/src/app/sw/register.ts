import type { QueryClient } from "@tanstack/vue-query";
import type { Router } from "vue-router";
import { Workbox } from "workbox-window";
import { activeWorkoutQuery } from "@/entities/workout";
import { basePath } from "@/shared/lib";
import { createTakeover, mayTakeOver } from "./takeover";

// Registered at the base path, so one host can serve several installations (06, "Request lifecycle").
export function registerServiceWorker(
  router: Router,
  queryClient: QueryClient,
): void {
  const workbox = new Workbox(`${basePath()}sw.js`, { scope: basePath() });
  const takeover = createTakeover(
    () => workbox.messageSkipWaiting(),
    async () => {
      const active = await queryClient
        .fetchQuery(activeWorkoutQuery)
        .catch(() => null);
      // Not knowing (offline, nothing cached) counts as a workout open.
      return mayTakeOver(
        String(router.currentRoute.value.name),
        active?.workout !== null,
      );
    },
  );
  workbox.addEventListener("waiting", () => void takeover.waiting());
  router.afterEach(() => void takeover.navigated());
  void workbox.register();
}
