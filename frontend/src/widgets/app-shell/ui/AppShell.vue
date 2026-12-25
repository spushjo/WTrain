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
    <NavBar v-if="!route.meta.focused" :active="section" />
    <main
      id="main"
      ref="main"
      class="app-shell__main"
      :class="{ 'app-shell__main--focused': route.meta.focused }"
    >
      <!-- Signed-in screens only: login says offline itself (05, "Log session"). -->
      <ConnectionBanner v-if="route.name !== 'login'" :status="outbox.status" />
      <RouterView />
    </main>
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

.app-shell__main {
  @apply mx-auto flex w-full max-w-6xl flex-1 flex-col gap-6 px-4 pt-4 pb-28;
}

.app-shell__main--focused {
  @apply max-w-xl;
}

@media (width >= 64rem) {
  .app-shell {
    @apply flex-row;
  }

  .app-shell__main {
    @apply px-10 pt-8 pb-10;
  }
}
</style>
