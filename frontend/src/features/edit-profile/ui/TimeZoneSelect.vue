<script setup lang="ts">
import {
  ComboboxAnchor,
  ComboboxContent,
  ComboboxEmpty,
  ComboboxInput,
  ComboboxItem,
  ComboboxRoot,
  ComboboxViewport,
} from "reka-ui";
import { computed } from "vue";
import { useI18n } from "vue-i18n";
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
          </ComboboxItem>
        </ComboboxViewport>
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
  @apply min-h-12 w-full min-w-0 rounded-md border border-control bg-surface px-4 font-body text-base text-ink;
}

.select-input__content {
  @apply absolute inset-x-0 top-full z-30 mt-1 max-h-72 overflow-y-auto rounded-md border border-line bg-surface p-1 shadow-overlay;
}

.select-input__empty {
  @apply px-3 py-2 text-muted;
}

.select-input__option {
  @apply flex min-h-11 cursor-pointer items-center rounded-sm px-3 text-base text-ink;
}

.select-input__option[data-highlighted] {
  @apply bg-sunken;
}

.select-input__option[data-state="checked"] {
  @apply font-bold;
}
</style>
