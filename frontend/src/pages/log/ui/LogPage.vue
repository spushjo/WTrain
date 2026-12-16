<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { computed } from "vue";
import { useI18n } from "vue-i18n";
import { useRoute } from "vue-router";
import { workoutQuery } from "@/entities/workout";
import { messageKeyOf } from "@/shared/api";
import { AppSkeleton, ErrorState, PageHeader } from "@/shared/ui";

const { t } = useI18n();
const route = useRoute();
const workout = useQuery(computed(() => workoutQuery(String(route.params.id))));
// F-017 adds the set form; until then the screen names the exercise being logged.
const current = computed(() => workout.data.value?.exercises.at(-1));
</script>

<template>
  <div class="log-page">
    <PageHeader
      :eyebrow="t('log.title')"
      :title="current?.exercise_name ?? t('log.title')"
    />
    <AppSkeleton v-if="workout.isPending.value" />
    <ErrorState
      v-else-if="workout.isError.value"
      :message="t(messageKeyOf(workout.error.value))"
      :busy="workout.isFetching.value"
      @retry="workout.refetch()"
    />
    <p v-else class="log-page__placeholder">{{ t("common.coming_soon") }}</p>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.log-page {
  @apply flex flex-col gap-6;
}

.log-page__placeholder {
  @apply text-muted;
}
</style>
