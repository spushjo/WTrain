<script setup lang="ts">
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
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.select-input {
  @apply relative;
}

.select-input__input {
  @apply min-h-12 w-full min-w-0 rounded-field border border-field-line bg-field px-4 font-body text-base text-ink;
}
</style>
