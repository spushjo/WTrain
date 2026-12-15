<script setup lang="ts">
import { keepPreviousData, useQuery } from "@tanstack/vue-query";
import { computed, ref } from "vue";
import { useI18n } from "vue-i18n";
import { exercisesQuery, methodWords } from "@/entities/exercise";
import { profileQuery } from "@/entities/owner";
import { type Exercise, messageKeyOf } from "@/shared/api";
import { daysSinceLocalDate } from "@/shared/lib";
import {
  AppBadge,
  AppButton,
  AppPanel,
  AppSkeleton,
  EmptyState,
  ErrorState,
  PageHeader,
} from "@/shared/ui";

const { t } = useI18n();
const showArchived = ref(false);
// The shown list stays while the other one loads, so the toggle does not flash a skeleton.
const exercises = useQuery(
  computed(() => ({
    ...exercisesQuery(showArchived.value),
    placeholderData: keepPreviousData,
  })),
);
const profile = useQuery(profileQuery);

// Session count and days since last trained (05, "Exercises"); both are empty until F-015.
function history(e: Exercise): string {
  const sessions = t("exercises.sessions", e.session_count);
  if (e.last_trained_local_date === null)
    return `${sessions} · ${t("exercises.never_trained")}`;
  const zone = profile.data.value?.time_zone ?? "UTC";
  const days = daysSinceLocalDate(e.last_trained_local_date, zone);
  return `${sessions} · ${t("exercises.days_since", days)}`;
}
</script>

<template>
  <div class="exercises-page">
    <PageHeader :title="t('exercises.title')">
      <template #actions>
        <AppButton variant="primary" :to="{ name: 'exercise-new' }">
          {{ t("exercises.new") }}
        </AppButton>
      </template>
    </PageHeader>
    <AppButton
      class="exercises-page__toggle"
      variant="ghost"
      :aria-pressed="showArchived"
      @click="showArchived = !showArchived"
    >
      {{ t("exercises.show_archived") }}
    </AppButton>
    <AppPanel>
      <AppSkeleton v-if="exercises.isPending.value" />
      <ErrorState
        v-else-if="exercises.isError.value"
        :message="t(messageKeyOf(exercises.error.value))"
        :busy="exercises.isFetching.value"
        @retry="exercises.refetch()"
      />
      <EmptyState
        v-else-if="!exercises.data.value?.items.length"
        :message="t('exercises.empty')"
      >
        <AppButton variant="primary" :to="{ name: 'exercise-new' }">
          {{ t("exercises.new") }}
        </AppButton>
      </EmptyState>
      <ul
        v-else
        class="exercises-page__list"
        :aria-label="t('exercises.title')"
      >
        <li
          v-for="e in exercises.data.value.items"
          :key="e.id"
          class="exercises-page__item"
        >
          <div class="exercises-page__text">
            <p class="exercises-page__name">
              {{ e.name }}
              <AppBadge v-if="e.archived">{{
                t("exercises.archived")
              }}</AppBadge>
            </p>
            <p class="exercises-page__detail">{{ methodWords(e, t) }}</p>
            <p class="exercises-page__detail">{{ history(e) }}</p>
          </div>
          <AppButton
            variant="ghost"
            :to="{ name: 'exercise-edit', params: { id: e.id } }"
            :aria-label="t('exercises.edit_label', { name: e.name })"
          >
            {{ t("exercises.edit") }}
          </AppButton>
        </li>
      </ul>
    </AppPanel>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.exercises-page {
  @apply flex flex-col gap-6;
}

.exercises-page__toggle {
  @apply self-start;
}

.exercises-page__list {
  @apply m-0 flex list-none flex-col p-0;
}

.exercises-page__item {
  @apply flex items-center justify-between gap-4 border-b border-line py-3 last:border-b-0;
}

.exercises-page__text {
  @apply flex min-w-0 flex-col gap-1;
}

.exercises-page__name {
  @apply flex flex-wrap items-center gap-2 font-bold text-ink;
}

.exercises-page__detail {
  @apply text-sm text-muted;
}
</style>
