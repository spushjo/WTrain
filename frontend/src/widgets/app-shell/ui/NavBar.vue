<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import { AppIcon, type IconName } from "@/shared/ui";
import type { Section } from "../model/sections";

defineProps<{ active?: Section }>();
const { t } = useI18n();

const items = computed<
  { name: Section; label: string; icon: IconName; thin: IconName }[]
>(() => [
  {
    name: "today",
    label: t("nav.today"),
    icon: "home",
    thin: "home-thin",
  },
  {
    name: "history",
    label: t("nav.history"),
    icon: "clock",
    thin: "clock-thin",
  },
  {
    name: "exercises",
    label: t("nav.exercises"),
    icon: "dumbbell",
    thin: "dumbbell-thin",
  },
  {
    name: "settings",
    label: t("nav.settings"),
    icon: "settings",
    thin: "settings-thin",
  },
]);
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
        <AppIcon
          class="nav-bar__icon nav-bar__icon--thin"
          :name="item.thin"
          :size="28"
        />
        <AppIcon class="nav-bar__icon" :name="item.icon" />
        <span class="nav-bar__label">{{ item.label }}</span>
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
  @apply flex min-h-16 flex-col items-center justify-center gap-1 text-base font-medium text-muted no-underline;
}

.nav-bar__item--active {
  @apply text-ink;
}

.nav-bar__label {
  @apply text-xs;
}

.nav-bar__icon {
  @apply hidden text-muted;
}

.nav-bar__item--active .nav-bar__icon {
  @apply text-accent;
}

.nav-bar__icon--thin {
  @apply block text-glass-ink;
}

.nav-bar__item--active .nav-bar__icon--thin {
  @apply text-tab-active;

  filter: drop-shadow(
    0 0 10px color-mix(in srgb, currentcolor 80%, transparent)
  );
}

@media (width >= 64rem) {
  .nav-bar {
    @apply sticky top-0 flex h-dvh w-60 shrink-0 flex-col gap-1 border-t-0 border-r px-4 py-6;
  }

  .nav-bar__brand {
    @apply mb-6 block px-3 text-xl font-bold text-ink;
  }

  .nav-bar__item {
    @apply min-h-12 flex-row justify-start gap-3 rounded-pill px-3 font-regular text-ink;
  }

  .nav-bar__item--active {
    @apply bg-selected;
  }

  .nav-bar__label {
    @apply text-base;
  }

  .nav-bar__icon {
    @apply block;
  }

  .nav-bar__icon--thin {
    @apply hidden;
  }
}
</style>
