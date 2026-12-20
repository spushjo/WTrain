<script setup lang="ts">
import { useInfiniteQuery, useQuery } from "@tanstack/vue-query";
import { computed, nextTick, ref } from "vue";
import { useI18n } from "vue-i18n";
import { useRoute, useRouter } from "vue-router";
import { exercisesQuery } from "@/entities/exercise";
import { type WorkoutFilters, workoutListQuery } from "@/entities/workout";
import {
  AppButton,
  AppPanel,
  AppSkeleton,
  EmptyState,
  ErrorState,
  FormField,
  PageHeader,
  SelectInput,
  TextInput,
} from "@/shared/ui";
import WorkoutList from "./WorkoutList.vue";

const { t } = useI18n();
const route = useRoute();
const router = useRouter();

// The filters live in the query string, so a filtered list can be reloaded and shared (05, "History").
type FilterName = keyof WorkoutFilters;
function filter(name: FilterName) {
  return computed({
    get: () => {
      const v = route.query[name];
      return typeof v === "string" ? v : "";
    },
    set: (v: string) => {
      const query = { ...route.query };
      if (v) query[name] = v;
      else delete query[name];
      void router.replace({ query });
    },
  });
}
const exerciseId = filter("exercise_id");
const from = filter("from");
const to = filter("to");
const filtered = computed(() => !!(exerciseId.value || from.value || to.value));

const list = useInfiniteQuery(
  computed(() =>
    workoutListQuery({
      exercise_id: exerciseId.value,
      from: from.value,
      to: to.value,
    }),
  ),
);
// Archived exercises still have history, so the filter and the totals need them too.
const exercises = useQuery(exercisesQuery(true));

const workouts = computed(
  () => list.data.value?.pages.flatMap((p) => p.items) ?? [],
);
const measures = computed(() =>
  Object.fromEntries(
    (exercises.data.value?.items ?? []).map((e) => [e.id, e.measure]),
  ),
);
const exerciseOptions = computed(() => [
  { value: "", label: t("history.all_exercises") },
  ...(exercises.data.value?.items ?? []).map((e) => ({
    value: e.id,
    label: e.name,
  })),
]);
const failed = computed(() => {
  if (list.isError.value && !list.data.value) return list;
  return exercises.isError.value ? exercises : null;
});

const workoutList = ref<InstanceType<typeof WorkoutList> | null>(null);
async function loadMore() {
  const shown = workouts.value.length;
  await list.fetchNextPage();
  const first = workouts.value[shown];
  if (!first) return;
  await nextTick();
  workoutList.value?.focusWorkout(first.id);
}
</script>

<template>
  <div class="history-page">
    <PageHeader :title="t('history.title')" />
    <AppPanel>
      <form
        class="history-page__filters"
        role="search"
        :aria-label="t('history.filters')"
        @submit.prevent
      >
        <FormField
          v-slot="{ id }"
          class="history-page__exercise"
          :label="t('history.exercise')"
        >
          <SelectInput
            :id="id"
            v-model="exerciseId"
            :options="exerciseOptions"
          />
        </FormField>
        <FormField v-slot="{ id }" :label="t('history.from')">
          <TextInput :id="id" v-model="from" type="date" />
        </FormField>
        <FormField v-slot="{ id }" :label="t('history.to')">
          <TextInput :id="id" v-model="to" type="date" />
        </FormField>
      </form>
    </AppPanel>
    <AppPanel v-if="list.isPending.value || exercises.isPending.value">
      <AppSkeleton />
    </AppPanel>
    <AppPanel v-else-if="failed">
      <ErrorState
        :error="failed.error.value"
        :busy="failed.isFetching.value"
        @retry="failed.refetch()"
      />
    </AppPanel>
    <AppPanel v-else-if="!workouts.length">
      <EmptyState
        :message="filtered ? t('history.no_match') : t('history.empty')"
      >
        <AppButton v-if="!filtered" variant="primary" :to="{ name: 'today' }">
          {{ t("history.go_today") }}
        </AppButton>
      </EmptyState>
    </AppPanel>
    <template v-else>
      <WorkoutList
        ref="workoutList"
        :workouts="workouts"
        :measures="measures"
      />
      <AppPanel v-if="list.isFetchNextPageError.value">
        <ErrorState
          :error="list.error.value"
          :busy="list.isFetchingNextPage.value"
          @retry="loadMore"
        />
      </AppPanel>
      <AppButton
        v-else-if="list.hasNextPage.value"
        class="history-page__more"
        variant="minimal"
        :busy="list.isFetchingNextPage.value"
        @click="loadMore"
      >
        {{ t("history.load_more") }}
      </AppButton>
    </template>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.history-page {
  @apply flex flex-col gap-8;
}

/* The exercise select takes a row of its own; the two dates share the next, at every width. */
.history-page__filters {
  @apply grid grid-cols-2 gap-12;
}

.history-page__exercise {
  @apply col-span-2;
}

.history-page__more {
  @apply self-center;
}
</style>
