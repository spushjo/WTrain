<script setup lang="ts">
import { RadioGroupItem, RadioGroupRoot } from "reka-ui";
import { computed, useId } from "vue";
import { useI18n } from "vue-i18n";

// Presentation only: the page applies the choices (useTheme and useAccent live in features/switch-theme).
const theme = defineModel<string>("theme", { required: true });
const accent = defineModel<string>("accent", { required: true });
const { t } = useI18n();
// Radios of one name share a group across the whole document, so each picker has its own.
const groupName = useId();

const themes = computed(() => [
  { value: "system", label: t("theme.system") },
  { value: "light", label: t("theme.light") },
  { value: "dark", label: t("theme.dark") },
]);
const accents = computed(() => [
  { value: "classic", label: t("theme.accent_classic") },
  { value: "contrast", label: t("theme.accent_contrast") },
  { value: "ember", label: t("theme.accent_ember") },
]);

// Each tile is drawn in its own preset, in the theme the page shows now.
const shown = computed(() =>
  theme.value === "dark" ||
  (theme.value === "system" && matchMedia("(prefers-color-scheme: dark)").matches)
    ? "dark"
    : "light",
);
</script>

<template>
  <div class="appearance">
    <fieldset class="appearance__section">
      <legend class="appearance__legend">{{ t("theme.legend") }}</legend>
      <div class="appearance__radios" role="radiogroup">
        <label
          v-for="option in themes"
          :key="option.value"
          class="appearance__radio"
        >
          <input
            v-model="theme"
            class="appearance__input"
            type="radio"
            :name="groupName"
            :value="option.value"
          />
          <span class="appearance__control" />
          {{ option.label }}
        </label>
      </div>
    </fieldset>
    <fieldset class="appearance__section">
      <legend class="appearance__legend">{{ t("theme.accent_legend") }}</legend>
      <RadioGroupRoot
        v-model="accent"
        class="appearance__tiles"
        orientation="horizontal"
      >
        <RadioGroupItem
          v-for="option in accents"
          :key="option.value"
          :value="option.value"
          class="appearance__tile"
          :class="{ 'appearance__tile--selected': option.value === accent }"
        >
          <span class="appearance__frame">
            <span
              class="appearance__preview"
              :data-theme="shown"
              :data-accent="option.value"
            >
              <span class="appearance__header" />
              <span class="appearance__island">
                <span class="appearance__line" />
                <span class="appearance__line" />
                <span class="appearance__bar" />
              </span>
            </span>
          </span>
          <span class="appearance__label">{{ option.label }}</span>
        </RadioGroupItem>
      </RadioGroupRoot>
    </fieldset>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.appearance {
  @apply flex flex-col gap-20;
}

.appearance__section {
  min-width: 0;
  margin: 0;
  padding: 0;
  border: 0;
}

.appearance__legend {
  @apply mb-8;

  padding: 0;

  @apply text-body-strong font-body text-ink;
}

.appearance__radios {
  @apply flex flex-col;
}

.appearance__radio {
  @apply relative flex items-center gap-8;

  min-height: var(--size-target-min);

  @apply text-caption font-body text-ink cursor-pointer;
}

.appearance__input {
  @apply absolute;

  left: 0;
  width: var(--size-radio);
  height: var(--size-radio);
  margin: 0;
  opacity: 0;

  @apply cursor-pointer;
}

.appearance__control {
  @apply pointer-events-none relative flex-none;

  width: var(--size-radio);
  height: var(--size-radio);
  border: var(--border-1) solid var(--wt-control);

  @apply rounded-full bg-field;

  transition-property: background-color, border-color, box-shadow;
  transition-duration: var(--duration-fast);
  transition-timing-function: var(--easing-linear);
}

.appearance__radio:hover .appearance__control,
.appearance__radio:active .appearance__control {
  @apply bg-field-focus border-accent ring-3 ring-focus-halo;
}

.appearance__input:checked + .appearance__control {
  @apply border-accent bg-accent;
}

.appearance__input:checked + .appearance__control::after {
  content: "";

  @apply absolute;

  inset: 30%;

  @apply rounded-full bg-accent-ink;
}

.appearance__input:focus-visible + .appearance__control {
  outline: var(--border-2) solid var(--wt-focus);
  outline-offset: var(--border-2);
}

.appearance__tiles {
  @apply grid;

  grid-template-columns: repeat(3, minmax(0, 1fr));

  @apply gap-8;
}

.appearance__tile {
  @apply flex flex-col gap-8;

  min-width: 0;
  padding: 0;
  border: 0;

  @apply rounded-md bg-transparent text-muted text-body font-body text-left cursor-pointer;
}

.appearance__frame {
  @apply relative block;

  height: var(--size-tile-preview);

  @apply rounded-md overflow-hidden;
}

.appearance__frame::after {
  content: "";

  @apply absolute;

  inset: 0;
  border-radius: inherit;

  @apply inset-ring-1 inset-ring-line pointer-events-none;
}

.appearance__tile:hover .appearance__frame::after {
  @apply inset-ring-1 inset-ring-control;
}

.appearance__tile:active .appearance__frame::after {
  @apply inset-ring-1 inset-ring-accent;
}

.appearance__tile--selected {
  @apply text-ink;
}

.appearance__tile--selected .appearance__frame::after,
.appearance__tile--selected:hover .appearance__frame::after {
  @apply inset-ring-2 inset-ring-accent;
}

.appearance__preview {
  @apply absolute;

  inset: 0;

  @apply bg-bg;
}

.appearance__header {
  @apply block;

  height: calc(var(--spacing-12) * 3);

  @apply bg-header;
}

.appearance__island {
  @apply absolute left-20;

  right: 0;
  top: calc(var(--spacing-12) * 4);
  bottom: 0;

  @apply flex flex-col gap-6 p-12 rounded-tl-sm bg-surface;
}

.appearance__line {
  width: 70%;
  height: var(--spacing-8);

  @apply rounded-pill bg-sunken;
}

.appearance__line + .appearance__line {
  width: 50%;
}

.appearance__bar {
  width: 45%;
  height: var(--spacing-12);

  @apply rounded-pill bg-accent;
}

.appearance__label {
  padding: 0 var(--spacing-2);
}

@media (prefers-reduced-motion: reduce) {
  .appearance__control {
    transition: none;
  }
}
</style>
