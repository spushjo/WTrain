<script setup lang="ts">
import {
  ComboboxAnchor,
  ComboboxContent,
  ComboboxEmpty,
  ComboboxInput,
  ComboboxItem,
  ComboboxRoot,
} from "reka-ui";
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import { AppIcon } from "@/shared/ui";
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
        <AppIcon class="select-input__icon" name="chevron-down" :size="22" />
      </ComboboxAnchor>
      <ComboboxContent class="select-input__content">
        <ComboboxEmpty class="select-input__empty">
          {{ t("profile.no_time_zone") }}
        </ComboboxEmpty>
        <ComboboxItem
          v-for="zone in zones"
          :key="zone"
          :value="zone"
          class="select-input__option"
          :class="{ 'select-input__option--selected': zone === model }"
        >
          {{ zoneLabel(zone)
          }}<AppIcon
            v-if="zone === model"
            class="select-input__tick"
            name="tick"
            :size="20"
          />
        </ComboboxItem>
      </ComboboxContent>
    </ComboboxRoot>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.select-input {
  @apply relative;
}

.select-input__input {
  @apply block h-11 w-full cursor-pointer appearance-none rounded-field border border-field-line bg-field pr-9 pl-4.25 font-body text-base text-ink outline-transparent transition-colors duration-100 ease-linear hover:border-accent-subtle hover:bg-field-hover hover:shadow-field focus:border-accent focus:bg-field-hover focus:shadow-field;
}

.select-input__icon {
  @apply pointer-events-none absolute top-2.75 right-3 text-muted;
}

.select-input__content {
  @apply absolute inset-x-0 top-full z-10 mt-2 flex max-h-72 flex-col gap-1 overflow-y-auto rounded-panel bg-popover p-1.5 shadow-floating;

  corner-shape: superellipse(1.3);
}

.select-input__option {
  @apply flex cursor-pointer items-center justify-between rounded-item px-2.5 py-1.5 text-sm text-ink;
}

.select-input__option[data-highlighted] {
  @apply bg-selected;
}

.select-input__option--selected {
  @apply bg-selected font-medium;
}

.select-input__tick {
  @apply text-positive;
}

.select-input__empty {
  @apply px-2.5 py-1.5 text-sm text-muted;
}
</style>
