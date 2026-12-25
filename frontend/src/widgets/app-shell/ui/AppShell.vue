<script setup lang="ts">
import { computed, nextTick, onUnmounted, useTemplateRef } from "vue";
import { useI18n } from "vue-i18n";
import { START_LOCATION, useRoute, useRouter } from "vue-router";
import { useTheme } from "@/features/switch-theme";
import { useOutbox } from "@/shared/api";
import { useAnnouncer } from "@/shared/lib";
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

// The first load leaves focus at the top, where "Skip to content" is (05, "Accessibility").
const stopFollowing = router.afterEach(async (to, from, failure) => {
  if (failure) return;
  // Another path starts at its top; a new query, such as Log's exercise, keeps the place.
  // Before it renders, because Log then scrolls to the open set.
  if (to.path !== from.path) scrollTo(0, 0);
  await nextTick();
  const title = main.value?.querySelector("h1");
  if (!title) return;
  const text = title.textContent?.trim() ?? "";
  document.title = t("app.document_title", { page: text });
  if (from === START_LOCATION) return;
  title.tabIndex = -1;
  title.focus({ preventScroll: true });
  void announce(text);
});
onUnmounted(stopFollowing);
</script>

<template>
  <div class="app-shell">
    <a class="app-shell__skip" href="#main">{{ t("nav.skip") }}</a>
    <!-- Login has no page header, which on a phone is the tinted bar of the focused layout. -->
    <header
      class="app-shell__header"
      :class="{
        'app-shell__header--focused':
          route.meta.focused && route.name !== 'login',
      }"
    >
      <span class="app-shell__brand">{{ t("app.name") }}</span>
    </header>
    <div class="app-shell__body">
      <NavBar v-if="!route.meta.focused" :active="section" />
      <main
        id="main"
        ref="main"
        class="app-shell__main"
        :class="{ 'app-shell__main--focused': route.meta.focused }"
      >
        <div class="app-shell__columns">
          <div class="app-shell__column--wide">
            <!-- Signed-in screens only: login says offline itself (05, "Log session"). -->
            <ConnectionBanner
              v-if="route.name !== 'login'"
              :status="outbox.status"
            />
            <RouterView />
          </div>
          <!-- A page with a right column teleports its panels here (05, "Responsive rules"). -->
          <div id="aside" class="app-shell__column--narrow" />
        </div>
      </main>
    </div>
    <VisuallyHidden aria-live="polite">{{ message }}</VisuallyHidden>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.app-shell {
  @apply flex min-h-dvh flex-col;
}

.app-shell__skip {
  @apply sr-only;
}

.app-shell__skip:focus {
  @apply not-sr-only absolute top-2 left-2 z-30 rounded-pill bg-surface p-3 font-bold text-accent;
}

.app-shell__header {
  @apply sticky top-0 z-20 flex h-15 shrink-0 items-center justify-center bg-header shadow-header md:justify-start;
}

/* On a phone the focused layout's page header is the tinted bar itself. */
.app-shell__header--focused {
  @apply max-sm:hidden;
}

.app-shell__brand {
  @apply px-5 text-xl font-bold text-ink no-underline;
}

.app-shell__body {
  @apply mx-auto flex w-full flex-1 md:max-w-221 lg:max-w-320;
}

.app-shell__main {
  @apply mx-auto flex w-full min-w-0 flex-col gap-2 pb-20 sm:max-w-160 sm:pt-4 md:mr-0 md:pb-4 lg:max-w-none lg:pl-12.5;
}

.app-shell__main--focused {
  @apply max-md:pb-0 md:mr-auto lg:max-w-160 lg:pl-0;
}

.app-shell__columns {
  @apply flex flex-col gap-2 lg:flex-row lg:items-start lg:justify-between;
}

.app-shell__column--wide {
  @apply flex min-w-0 flex-col gap-2 lg:w-160;
}

.app-shell__column--narrow {
  @apply flex min-w-0 flex-col gap-2 lg:mr-2.5 lg:w-75;
}

/* The focused layout is one column, whose page header and action bar stick inside main. */
.app-shell__main--focused .app-shell__columns,
.app-shell__main--focused .app-shell__column--wide {
  @apply contents;
}

.app-shell__column--narrow:empty {
  @apply hidden;
}
</style>
