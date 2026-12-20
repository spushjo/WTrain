<script setup lang="ts">
import { computed, nextTick, onUnmounted, provide, useTemplateRef } from "vue";
import { useI18n } from "vue-i18n";
import { START_LOCATION, useRoute, useRouter } from "vue-router";
import { useAccent, useTheme } from "@/features/switch-theme";
import { useOutbox } from "@/shared/api";
import { shellRailKey, shellRailTarget, useAnnouncer } from "@/shared/lib";
import { VisuallyHidden } from "@/shared/ui";
import { sectionOf } from "../model/sections";
import ConnectionBanner from "./ConnectionBanner.vue";
import NavBar from "./NavBar.vue";

const { t } = useI18n();
const route = useRoute();
const router = useRouter();
const main = useTemplateRef<HTMLElement>("main");
const { message, announce } = useAnnouncer();
const section = computed(() => sectionOf(route.name));
const outbox = useOutbox();
useTheme();
useAccent();
provide(shellRailKey, true);
// Login and Setup are cards on the bare canvas: no header, no navigation (05, "Login").
const bare = computed(() => route.name === "login" || route.name === "setup");

// The first load leaves focus at the top, where "Skip to content" is (05, "Accessibility").
const stopFollowing = router.afterEach(async (_to, from, failure) => {
  if (failure) return;
  await nextTick();
  const title = main.value?.querySelector("h1");
  if (!title) return;
  const text = title.textContent?.trim() ?? "";
  document.title = t("app.document_title", { page: text });
  if (from === START_LOCATION) return;
  title.tabIndex = -1;
  title.focus();
  void announce(text);
});
onUnmounted(stopFollowing);
</script>

<template>
  <div class="app-shell">
    <a class="app-shell__skip" href="#main">{{ t("nav.skip") }}</a>
    <header v-if="!bare" class="app-shell__header">
      <div class="app-shell__header-inner">
        <RouterLink class="app-shell__wordmark" :to="{ name: 'today' }">
          {{ t("app.name") }}
        </RouterLink>
      </div>
    </header>
    <!-- Signed-in screens only: login says offline itself (05, "Log session"). -->
    <ConnectionBanner v-if="route.name !== 'login'" :status="outbox.status" />
    <div class="app-shell__columns">
      <div v-if="!route.meta.focused" class="app-shell__nav">
        <NavBar :active="section" />
      </div>
      <main
        id="main"
        ref="main"
        class="app-shell__main"
        :class="{ 'app-shell__main--focused': route.meta.focused }"
      >
        <RouterView />
      </main>
      <aside :id="shellRailTarget" class="app-shell__column--narrow" />
    </div>
    <VisuallyHidden aria-live="polite">{{ message }}</VisuallyHidden>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.app-shell {
  container: shell / inline-size;

  @apply min-h-dvh bg-bg;
}

.app-shell__skip {
  @apply absolute top-8 left-16 inline-flex items-center rounded-pill bg-raised text-button-l font-body text-ink shadow-floating;

  z-index: var(--z-alerts);
  height: var(--size-control-l);
  padding: 0 var(--spacing-20);
  transform: translateY(-200%);
}

.app-shell__skip:focus-visible {
  transform: none;
}

.app-shell__header {
  @apply sticky bg-header;

  top: 0;
  z-index: var(--z-header);
  height: var(--size-header);
}

.app-shell__header-inner {
  @apply mx-auto flex h-full items-center gap-12;

  max-width: var(--layout-frame);
  padding: 0 var(--spacing-10);
}

.app-shell__wordmark {
  @apply inline-flex items-center text-wordmark font-wordmark text-ink;

  min-height: var(--size-target-min);
  padding: 0 var(--spacing-10);
}

.app-shell__columns {
  @apply mx-auto grid pt-20;

  grid-template-columns: var(--layout-nav) var(--layout-main) var(--layout-rail);
  column-gap: var(--layout-gutter);
  max-width: var(--layout-frame);
}

.app-shell__nav {
  @apply sticky self-start pl-10;

  top: calc(var(--size-header) + var(--spacing-20));
}

.app-shell__main {
  @apply flex flex-col gap-8 pb-24;

  min-width: 0;
}

.app-shell__main--focused {
  @apply mx-auto w-full;

  grid-column: 1 / -1;
  max-width: var(--layout-main);
}

.app-shell__column--narrow {
  @apply flex flex-col gap-16;

  width: var(--layout-widget);
}

.app-shell__column--narrow:empty {
  @apply hidden;
}

@container shell (width < 1240px) {
  .app-shell__columns {
    @apply justify-center;

    grid-template-columns: var(--layout-nav) var(--layout-main);
    column-gap: var(--layout-gutter-compact);
  }

  .app-shell__column--narrow {
    @apply w-auto;

    grid-column: 2;
  }
}

@container shell (width < 925px) {
  .app-shell__columns {
    grid-template-columns: minmax(0, var(--layout-main));

    /* Room for the floating tab bar, so the last row is never covered. */
    padding-bottom: calc(var(--size-tabbar) + var(--spacing-24));
  }

  .app-shell__columns:has(.app-shell__main--focused) {
    padding-bottom: 0;
  }

  .app-shell__column--narrow {
    @apply gap-8;

    grid-column: 1;
  }

  .app-shell__nav {
    @apply static;

    padding: 0;
  }

  .app-shell__main {
    @apply pb-8;
  }

  /* Room for the floating action bar and the rest timer on the Log screen. */
  .app-shell__main--focused {
    padding-bottom: calc(var(--size-control-xl) * 4 + var(--spacing-24));
  }

  .app-shell__header-inner {
    @apply justify-center;
  }
}

@container shell (width < 640px) {
  .app-shell__columns {
    padding-top: 0;
  }
}
</style>
