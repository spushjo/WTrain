<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import type { Section } from "../model/sections";

defineProps<{ active?: Section }>();
const { t } = useI18n();

// Icon paths from the mockups' nav-bar (docs/mockups/dashboard.html).
const items = computed<{ name: Section; label: string; paths: string[] }[]>(
  () => [
    {
      name: "today",
      label: t("nav.today"),
      paths: [
        "M4 10.5 12 4l8 6.5V20a1 1 0 0 1-1 1h-5v-6h-4v6H5a1 1 0 0 1-1-1z",
      ],
    },
    {
      name: "history",
      label: t("nav.history"),
      paths: ["M12 7v5l3 2", "M3.5 12a8.5 8.5 0 1 0 2.5-6", "M3 4v4h4"],
    },
    {
      name: "exercises",
      label: t("nav.exercises"),
      paths: ["M6 8v8M3.5 10v4M18 8v8M20.5 10v4M6 12h12"],
    },
    {
      name: "settings",
      label: t("nav.settings"),
      paths: [
        "M12 9a3 3 0 1 0 0 6 3 3 0 0 0 0-6z",
        "M12 2.5v3M12 18.5v3M4.2 6.2l2.1 2.1M17.7 15.7l2.1 2.1M2.5 12h3M18.5 12h3M4.2 17.8l2.1-2.1M17.7 8.3l2.1-2.1",
      ],
    },
  ],
);
</script>

<template>
  <nav class="nav-bar" :aria-label="t('nav.label')">
    <span class="nav-bar__brand">{{ t("app.name") }}</span>
    <RouterLink
      v-for="item in items"
      :key="item.name"
      v-slot="{ href, navigate }"
      :to="{ name: item.name }"
      custom
    >
      <a
        :href="href"
        class="nav-bar__item"
        :class="{ 'nav-bar__item--active': item.name === active }"
        :aria-current="item.name === active ? 'page' : undefined"
        @click="navigate"
      >
        <svg
          class="nav-bar__icon"
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
          stroke-width="1.8"
          stroke-linecap="round"
          stroke-linejoin="round"
          aria-hidden="true"
        >
          <path v-for="d in item.paths" :key="d" :d="d" />
        </svg>
        <span>{{ item.label }}</span>
      </a>
    </RouterLink>
  </nav>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.nav-bar {
  @apply fixed inset-x-0 bottom-0 z-20 grid grid-cols-4 border-t border-line bg-surface;
}

.nav-bar__brand {
  @apply hidden;
}

.nav-bar__item {
  @apply flex min-h-16 flex-col items-center justify-center gap-1 text-xs font-semibold text-muted no-underline;
}

.nav-bar__item--active {
  @apply text-ink;
}

.nav-bar__icon {
  @apply size-6;
}

.nav-bar__item--active .nav-bar__icon {
  @apply text-accent;
}

@media (width >= 64rem) {
  .nav-bar {
    @apply sticky top-0 flex h-dvh w-60 shrink-0 flex-col gap-1 border-t-0 border-r px-4 py-6;
  }

  .nav-bar__brand {
    @apply mb-6 block px-3 font-display text-2xl font-semibold text-ink;
  }

  .nav-bar__item {
    @apply min-h-12 flex-row justify-start gap-3 rounded-md px-3 text-base;
  }

  .nav-bar__item--active {
    @apply bg-sunken;
  }
}
</style>
