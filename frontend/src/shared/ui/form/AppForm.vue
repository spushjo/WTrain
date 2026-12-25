<template>
  <form class="form">
    <slot />
    <div v-if="$slots.row" class="form__row">
      <div v-if="$slots.wide" class="form__wide"><slot name="wide" /></div>
      <slot name="row" />
    </div>
    <div v-if="$slots.actions" class="form__actions">
      <slot name="actions" />
    </div>
  </form>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.form {
  @apply flex flex-col gap-5;
}

/* Short fields share a row; from sm the whole set does. */
.form__row {
  @apply grid grid-cols-2 gap-x-3 gap-y-5 sm:grid-flow-col sm:auto-cols-fr sm:grid-cols-none;
}

/* A date and its calendar button need more than half of a 320 px screen. */
@media (width < 22rem) {
  .form__row:has([type="date"]) {
    @apply grid-cols-1;
  }
}

.form__wide {
  @apply max-sm:col-span-full;
}

.form__actions {
  @apply flex flex-wrap gap-2;
}
</style>
