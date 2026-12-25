<script setup lang="ts">
import AppIcon from "../icon/AppIcon.vue";

export interface SelectOption {
  value: string;
  label: string;
}

defineProps<{ id?: string; options: SelectOption[]; describedBy?: string }>();
const model = defineModel<string>({ required: true });
</script>

<template>
  <div class="select-input">
    <!-- eslint-disable-next-line vuejs-accessibility/form-control-has-label -- FormField or aria-label names it at each use -->
    <select
      :id="id"
      v-model="model"
      class="select-input__input"
      :aria-describedby="describedBy"
    >
      <option
        v-for="option in options"
        :key="option.value"
        :value="option.value"
      >
        {{ option.label }}
      </option>
    </select>
    <AppIcon class="select-input__icon" name="chevron-down" :size="22" />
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
</style>
