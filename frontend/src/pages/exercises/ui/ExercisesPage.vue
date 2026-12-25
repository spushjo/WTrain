<script setup lang="ts">
import { keepPreviousData, useQuery } from "@tanstack/vue-query";
import { computed, ref } from "vue";
import { useI18n } from "vue-i18n";
import { exercisesQuery, methodWords } from "@/entities/exercise";
import { profileQuery } from "@/entities/owner";
import type { Exercise } from "@/shared/api";
import { daysSinceLocalDate } from "@/shared/lib";
import {
  AppButton,
  AppPanel,
  AppSkeleton,
  CheckboxGroup,
  EmptyState,
  ErrorState,
  PageHeader,
  RowList,
  type RowListItem,
} from "@/shared/ui";

const { t } = useI18n();
const filters = ref<string[]>([]);
// The shown list stays while the other one loads, so the toggle does not flash a skeleton.
const exercises = useQuery(
  computed(() => ({
    ...exercisesQuery(filters.value.includes("archived")),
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

const rows = computed<RowListItem[]>(() =>
  (exercises.data.value?.items ?? []).map((e) => ({
    id: e.id,
    name: e.name,
    to: { name: "exercise", params: { id: e.id } },
    badge: e.archived ? t("exercises.archived") : undefined,
    details: [methodWords(e, t), history(e)],
  })),
);
</script>

<template>
  <div class="exercises-page">
    <PageHeader :title="t('exercises.title')">
      <template #actions>
        <AppButton variant="primary" small :to="{ name: 'exercise-new' }">
          {{ t("exercises.new") }}
        </AppButton>
      </template>
    </PageHeader>
    <AppPanel joined>
      <CheckboxGroup
        v-model="filters"
        :options="[{ value: 'archived', label: t('exercises.show_archived') }]"
      />
      <AppSkeleton v-if="exercises.isPending.value" />
      <ErrorState
        v-else-if="exercises.isLoadingError.value"
        :error="exercises.error.value"
        :busy="exercises.isFetching.value"
        @retry="exercises.refetch()"
      />
      <EmptyState
        v-else-if="!rows.length"
        :message="t('exercises.empty')"
      >
        <AppButton variant="primary" :to="{ name: 'exercise-new' }">
          {{ t("exercises.new") }}
        </AppButton>
      </EmptyState>
      <RowList v-else :label="t('exercises.title')" :items="rows">
        <template #action="{ item }">
          <AppButton
            small
            :to="{ name: 'exercise-edit', params: { id: item.id } }"
            :aria-label="t('exercises.edit_label', { name: item.name })"
          >
            {{ t("exercises.edit") }}
          </AppButton>
        </template>
      </RowList>
    </AppPanel>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.exercises-page {
  @apply flex flex-col gap-2;
}
</style>
