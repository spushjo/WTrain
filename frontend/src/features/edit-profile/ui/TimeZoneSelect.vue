<script setup lang="ts">
import {
  ComboboxAnchor,
  ComboboxContent,
  ComboboxEmpty,
  ComboboxInput,
  ComboboxItem,
  ComboboxItemIndicator,
  ComboboxRoot,
  ComboboxViewport,
} from "reka-ui";
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import { icons } from "@/shared/lib";
import { timeZones, zoneLabel } from "../lib/zones";

defineProps<{ id?: string; describedBy?: string }>();
const model = defineModel<string>({ required: true });
const { t } = useI18n();
const zones = computed(() => timeZones(model.value));
</script>

<template>
  <!-- ComboboxRoot does not pass this file's scope to its element, so the block has its own. -->
  <div class="select-input">
    <ComboboxRoot v-model="model">
      <ComboboxAnchor>
        <ComboboxInput
          :id="id"
          class="select-input__input"
          :display-value="zoneLabel"
          :aria-describedby="describedBy"
          open-on-click
        />
        <svg
          class="select-input__chevron"
          viewBox="0 0 24 24"
          width="20"
          height="20"
          fill="none"
          stroke="currentColor"
          stroke-width="2.3"
          stroke-linecap="round"
          stroke-linejoin="round"
          aria-hidden="true"
        >
          <path v-for="d in icons['chevron-down']" :key="d" :d="d" />
        </svg>
      </ComboboxAnchor>
      <ComboboxContent class="select-input__content">
        <ComboboxViewport>
          <ComboboxEmpty class="select-input__empty">
            {{ t("profile.no_time_zone") }}
          </ComboboxEmpty>
          <ComboboxItem
            v-for="zone in zones"
            :key="zone"
            :value="zone"
            class="select-input__option"
          >
            {{ zoneLabel(zone) }}
            <ComboboxItemIndicator>
              <svg
                class="select-input__icon"
                viewBox="0 0 24 24"
                width="16"
                height="16"
                fill="none"
                stroke="currentColor"
                stroke-width="2.1"
                stroke-linecap="round"
                stroke-linejoin="round"
                aria-hidden="true"
              >
                <path v-for="d in icons.check" :key="d" :d="d" />
              </svg>
            </ComboboxItemIndicator>
          </ComboboxItem>
        </ComboboxViewport>
      </ComboboxContent>
    </ComboboxRoot>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.select-input__icon {
  @apply block flex-none;
}

.select-input__input {
  transition-property: background-color, border-color, box-shadow;
  transition-duration: var(--duration-fast);
  transition-timing-function: var(--easing-linear);

  @apply w-full;

  height: var(--size-control-xl);
  padding: 0 var(--size-control-xl) 0 var(--spacing-20);
  border: var(--border-1) solid var(--wt-control);

  @apply rounded-pill bg-field text-ink text-body font-body appearance-none;
}

.select-input__input:focus-visible {
  @apply outline-none;
}

.select-input__input:focus {
  @apply border-accent bg-field-focus inset-ring-1 inset-ring-accent ring-3 ring-focus-halo;
}

.select-input {
  @apply relative;

  max-width: var(--layout-field-max);
}

.select-input__chevron {
  @apply absolute right-16;

  top: 50%;
  transform: translateY(-50%);

  @apply text-muted pointer-events-none;
}

.select-input__content {
  @apply mt-8 p-8 rounded-island bg-popover shadow-floating;

  max-height: var(--size-popover-max);

  @apply overflow-auto;

  animation: wt-popover-in var(--duration-popover) var(--easing-emphasized-out);
  transform-origin: top center;
}

.select-input__option {
  @apply flex items-center justify-between gap-8;

  min-height: var(--size-target-min);
  padding: 0 var(--spacing-12);

  @apply rounded-pill text-body-small font-body text-ink cursor-pointer;
}

.select-input__option:hover,
.select-input__option[data-highlighted] {
  @apply bg-sunken;
}

.select-input__option[data-state="checked"] {
  @apply text-label font-body;
}

.select-input__option[data-state="checked"] .select-input__icon {
  @apply text-accent;
}

.select-input__empty {
  @apply p-12 text-body-small font-body text-muted;
}

@media (prefers-reduced-motion: reduce) {
  .select-input__input {
    transition: none;
  }

  .select-input__content {
    animation: none;
  }
}
</style>
