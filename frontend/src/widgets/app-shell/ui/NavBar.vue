<script setup lang="ts">
import { computed, ref } from "vue";
import { useI18n } from "vue-i18n";
import { AppIcon, type IconName } from "@/shared/ui";
import type { Section } from "../model/sections";

defineProps<{ active?: Section }>();
const { t } = useI18n();
// Both bounce at a tap (05, "Motion"), each until its own animation ends.
const tappedItem = ref<Section | null>(null);
const barTapped = ref(false);

function tap(name: Section) {
  tappedItem.value = name;
  barTapped.value = true;
}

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
    <div
      class="nav-bar__bar"
      :class="{ 'nav-bar__bar--tapped': barTapped }"
      @animationend.self="barTapped = false"
    >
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
          :class="{
            'nav-bar__item--active': item.name === active,
            'nav-bar__item--tapped': item.name === tappedItem,
          }"
          :aria-current="item.name === active ? 'page' : undefined"
          @click="
            tap(item.name);
            navigate($event);
          "
          @animationend="tappedItem = null"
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
    </div>
  </nav>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.nav-bar {
  @apply fixed inset-x-0 bottom-0 z-20 px-4 py-2 md:sticky md:top-15 md:h-fit md:w-55 md:shrink-0 md:pt-4 md:pr-2 md:pb-4 md:pl-2.5;

  /* What scrolls under the tab bar fades out towards the edge of the screen. */
  @variant max-md {
    background-image: linear-gradient(to top, var(--wt-surface), transparent);
  }
}

.nav-bar__bar {
  @apply grid h-12.5 grid-cols-4 rounded-pill bg-glass text-glass-ink shadow-glass backdrop-blur-glass md:flex md:h-auto md:flex-col md:gap-1 md:rounded-none md:bg-transparent md:text-ink md:shadow-none md:backdrop-blur-none;
}

.nav-bar__item {
  @apply flex items-center justify-center rounded-pill text-base font-medium text-glass-ink no-underline md:h-12 md:justify-start md:pr-2.5 md:pl-3 md:font-regular md:text-ink md:hover:bg-surface;
}

.nav-bar__item--active {
  @apply text-tab-active md:bg-surface md:text-ink;
}

/* DTF's tab bar is icons only; the label stays for screen readers. */
.nav-bar__label {
  @apply sr-only md:not-sr-only;
}

.nav-bar__icon {
  @apply mr-3 hidden text-muted md:block;
}

.nav-bar__item--active .nav-bar__icon {
  @apply text-accent;
}

.nav-bar__icon--thin {
  @apply mr-0 block text-glass-ink md:hidden;
}

.nav-bar__bar--tapped {
  @apply max-md:animate-tab-bar;
}

.nav-bar__item--tapped .nav-bar__icon--thin {
  @apply animate-tab;
}

.nav-bar__item--active .nav-bar__icon--thin {
  @apply text-tab-active;

  filter: drop-shadow(0 0 10px color-mix(in srgb, currentcolor 80%, transparent));
}
</style>
