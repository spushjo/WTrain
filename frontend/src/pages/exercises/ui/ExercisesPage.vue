<script setup lang="ts">
import { keepPreviousData, useQuery } from "@tanstack/vue-query";
import { computed, ref } from "vue";
import { useI18n } from "vue-i18n";
import { exercisesQuery, methodWords } from "@/entities/exercise";
import { profileQuery } from "@/entities/owner";
import type { Exercise } from "@/shared/api";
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
    <AppPanel>
      <label class="exercises-page__toggle">
        <input
          v-model="showArchived"
          class="exercises-page__checkbox"
          type="checkbox"
        />
        {{ t("exercises.show_archived") }}
      </label>
      <AppSkeleton v-if="exercises.isPending.value" />
      <ErrorState
        v-else-if="exercises.isError.value"
        :error="exercises.error.value"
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
            <p class="exercises-page__title">
              <RouterLink
                class="exercises-page__name"
                :to="{ name: 'exercise', params: { id: e.id } }"
              >{{ e.name }}</RouterLink
              >
              <AppBadge v-if="e.archived">{{
                t("exercises.archived")
              }}</AppBadge>
            </p>
            <p class="exercises-page__detail">{{ methodWords(e, t) }}</p>
            <p class="exercises-page__detail">{{ history(e) }}</p>
          </div>
          <AppButton
            class="exercises-page__action"
            variant="secondary"
            small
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
  @apply flex flex-col gap-8;
}

.exercises-page__toggle {
  @apply flex items-center gap-12 self-start rounded-pill px-12 text-body-small font-body text-ink;

  min-height: var(--size-target-min);
  cursor: pointer;
}

.exercises-page__toggle:hover {
  @apply bg-sunken;
}

.exercises-page__checkbox {
  @apply flex-none cursor-pointer accent-accent;

  width: var(--size-checkbox);
  height: var(--size-checkbox);
}

.exercises-page__list {
  @apply flex flex-col;
}

.exercises-page__item {
  @apply flex items-center justify-between gap-12 py-12;

  border-bottom: var(--border-1) solid var(--wt-line);
}

.exercises-page__item:last-child {
  border-bottom: 0;
}

.exercises-page__text {
  @apply flex flex-col gap-2;

  min-width: 0;
}

.exercises-page__title {
  @apply flex flex-wrap items-center gap-8;
}

.exercises-page__name {
  @apply inline-flex items-center text-label font-body text-ink;

  min-height: var(--size-target-min);
}

.exercises-page__detail {
  @apply text-meta font-body text-muted;
}

.exercises-page__action {
  @apply flex-none;
}
</style>
