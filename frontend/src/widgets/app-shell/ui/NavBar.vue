<script setup lang="ts">
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import { icons } from "@/shared/lib";
import type { Section } from "../model/sections";

defineProps<{ active?: Section }>();
const { t } = useI18n();

const items = computed<{ name: Section; label: string }[]>(() => [
  { name: "today", label: t("nav.today") },
  { name: "history", label: t("nav.history") },
  { name: "exercises", label: t("nav.exercises") },
  { name: "settings", label: t("nav.settings") },
]);
</script>

<template>
  <nav class="nav-bar" :aria-label="t('nav.label')">
    <ul class="nav-bar__list">
      <li v-for="item in items" :key="item.name">
        <RouterLink v-slot="{ href, navigate }" :to="{ name: item.name }" custom>
          <a
            :href="href"
            class="nav-bar__item"
            :class="{ 'nav-bar__item--active': item.name === active }"
            :aria-current="item.name === active ? 'page' : undefined"
            @click="navigate"
          >
            <span class="nav-bar__icon">
              <svg
                viewBox="0 0 24 24"
                width="24"
                height="24"
                fill="none"
                stroke="currentColor"
                stroke-width="2"
                stroke-linecap="round"
                stroke-linejoin="round"
                aria-hidden="true"
              >
                <path v-for="d in icons[item.name]" :key="d" :d="d" />
              </svg>
            </span>
            <span class="nav-bar__label">{{ item.label }}</span>
          </a>
        </RouterLink>
      </li>
    </ul>
  </nav>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.nav-bar__list {
  @apply flex flex-col gap-4;

  width: var(--size-nav-list);
}

.nav-bar__item {
  @apply flex items-center gap-12 rounded-pill text-body font-body text-ink no-underline;

  height: var(--size-nav-item);
  padding: 0 var(--spacing-10) 0 var(--spacing-12);
}

.nav-bar__item:hover {
  @apply bg-surface;

  opacity: 1;
}

.nav-bar__item:active {
  @apply bg-sunken-hover;
}

.nav-bar__icon {
  @apply flex text-muted;
}

.nav-bar__item--active {
  @apply bg-surface;
}

.nav-bar__item--active .nav-bar__icon {
  @apply text-accent;
}

.nav-bar__label {
  min-width: 0;
}

/* Under 925 px: a floating glass tab bar, icons only; the labels stay as accessible names. */
@container shell (width < 925px) {
  .nav-bar {
    @apply fixed right-16 bottom-8 left-16;

    z-index: var(--z-tabbar);
  }

  .nav-bar__list {
    @apply grid auto-cols-fr grid-flow-col rounded-pill inset-ring-1 inset-ring-glass-border shadow-floating;

    width: auto;
    height: var(--size-tabbar);
    gap: 0;
    background: var(--wt-glass);
    backdrop-filter: var(--blur-glass);
  }

  .nav-bar__item {
    @apply justify-center bg-transparent;

    height: var(--size-tabbar);
    padding: 0;
  }

  .nav-bar__item:hover,
  .nav-bar__item:active {
    @apply bg-transparent;
  }

  .nav-bar__list:active {
    animation: wt-bar-bounce var(--duration-playful) var(--easing-overshoot);
  }

  .nav-bar__item:active .nav-bar__icon {
    animation: wt-icon-pop var(--duration-playful) var(--easing-overshoot);
  }

  .nav-bar__icon {
    @apply relative text-tabbar-icon;
  }

  .nav-bar__item--active .nav-bar__icon {
    @apply text-accent;
  }

  .nav-bar__item--active .nav-bar__icon::after {
    @apply absolute rounded-pill bg-accent;

    content: "";
    left: 0;
    top: calc(100% + var(--spacing-4));
    width: var(--size-icon-tabbar);
    height: var(--border-3);
  }

  .nav-bar__label {
    @apply absolute overflow-hidden whitespace-nowrap;

    width: var(--border-1);
    height: var(--border-1);
    clip-path: inset(50%);
  }
}

@media (prefers-reduced-motion: reduce) {
  .nav-bar__list:active,
  .nav-bar__item:active .nav-bar__icon {
    animation: none;
  }
}
</style>
