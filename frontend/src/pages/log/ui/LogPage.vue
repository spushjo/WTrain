<script setup lang="ts">
import { useQuery, useQueryClient } from "@tanstack/vue-query";
import { storeToRefs } from "pinia";
import { computed, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import { useRoute } from "vue-router";
import { exerciseQuery } from "@/entities/exercise";
import { putSet } from "@/entities/set";
import { workoutQuery } from "@/entities/workout";
import {
  messageKeyOf,
  queryKeys,
  type SetEntry,
  type SetPut,
  useOutboxStatus,
  type Workout,
} from "@/shared/api";
import { useAnnouncer, uuidv7 } from "@/shared/lib";
import {
  ActionBar,
  AppButton,
  AppSkeleton,
  ErrorState,
  FormMessage,
  NumberStepper,
  PageHeader,
  SegmentedControl,
} from "@/shared/ui";
import SetList, { type SetRow } from "./SetList.vue";

const { t } = useI18n();
const route = useRoute();
const queryClient = useQueryClient();
const { announce } = useAnnouncer();
const { pending } = storeToRefs(useOutboxStatus());

const workoutId = computed(() => String(route.params.id));
const workout = useQuery(computed(() => workoutQuery(workoutId.value)));
// The latest exercise is the one being logged; switching between exercises comes later (05, "Log session").
const entry = computed(() => workout.data.value?.exercises.at(-1));
const exercise = useQuery(
  computed(() => ({
    ...exerciseQuery(entry.value?.exercise_id ?? ""),
    enabled: entry.value !== undefined,
  })),
);

const logged = computed(() => entry.value?.sets ?? []);
const next = computed(() =>
  logged.value.reduce((n, s) => Math.max(n, s.position + 1), 0),
);
// A tapped logged set, open for correction; otherwise the next set is current.
const editing = ref<SetEntry | null>(null);
const current = computed(() => editing.value?.position ?? next.value);
// Until F-016's prefill the first set starts at 0 and each later one at the set before it,
// also after a reload; once logging, at the value just logged.
const value = ref(0);
watch(
  () => entry.value?.id,
  () => {
    value.value =
      logged.value.find((s) => s.position === next.value - 1)?.reps ?? 0;
  },
);
const rir = ref("skip");
const failed = ref<unknown>(null);

const rirOptions = computed(() => [
  { value: "skip", label: t("log.rir_skip") },
  ...["0", "1", "2", "3"].map((n) => ({ value: n, label: n })),
  { value: "4", label: t("log.rir_most") },
]);

const rows = computed<SetRow[]>(() => {
  const planned = Math.max(
    exercise.data.value?.default_sets ?? 0,
    next.value + 1,
  );
  return Array.from({ length: planned }, (_, position) => {
    const set = logged.value.find((s) => s.position === position);
    const waiting =
      set && pending.value.some((e) => e.path === `sets/${set.id}`);
    let status: SetRow["status"] = "upcoming";
    if (position === current.value) status = "current";
    else if (waiting) status = "pending";
    else if (set) status = "saved";
    return { position, reps: set?.reps ?? null, status };
  });
});

function select(position: number): void {
  const set = logged.value.find((s) => s.position === position);
  if (!set) return;
  editing.value = set;
  value.value = set.reps ?? 0;
  rir.value = set.rir === null ? "skip" : String(set.rir);
}

// The set shows at once and the write goes through the outbox; its row reads "Waiting to sync" until sent.
async function logSet(): Promise<void> {
  if (!entry.value || !exercise.data.value) return;
  const corrected = editing.value;
  const id = corrected?.id ?? uuidv7();
  const body: SetPut = {
    workout_exercise_id: entry.value.id,
    position: current.value,
    kind: corrected?.kind ?? "work",
    reps: value.value,
    duration_ms: null,
    load_g: corrected?.load_g ?? null,
    side: exercise.data.value.laterality === "unilateral" ? "each" : "none",
    rir: rir.value === "skip" ? null : Number(rir.value),
    completed_at: corrected ? corrected.completed_at : new Date().toISOString(),
  };
  const now = new Date().toISOString();
  keep({ ...body, id, created_at: now, updated_at: now });
  editing.value = null;
  rir.value = "skip";
  failed.value = null;
  try {
    keep(await putSet(id, body));
    void announce(t("log.saved", { n: body.position + 1 }));
  } catch (error) {
    failed.value = error;
  }
  void queryClient.invalidateQueries({
    queryKey: queryKeys.workout(workoutId.value),
  });
  void queryClient.invalidateQueries({ queryKey: queryKeys.exercises });
}

// Puts the set into the cached workout, replacing the one with its id.
function keep(set: SetEntry): void {
  queryClient.setQueryData<Workout>(
    queryKeys.workout(workoutId.value),
    (w) =>
      w && {
        ...w,
        exercises: w.exercises.map((e) =>
          e.id !== set.workout_exercise_id
            ? e
            : {
                ...e,
                sets: [...e.sets.filter((s) => s.id !== set.id), set].sort(
                  (a, b) => a.position - b.position,
                ),
              },
        ),
      },
  );
}
</script>

<template>
  <div class="log-page">
    <PageHeader
      :eyebrow="t('log.title')"
      :title="entry?.exercise_name ?? t('log.title')"
    />
    <AppSkeleton v-if="workout.isPending.value || exercise.isPending.value" />
    <ErrorState
      v-else-if="workout.isError.value || exercise.isError.value"
      :message="t(messageKeyOf(workout.error.value ?? exercise.error.value))"
      :busy="workout.isFetching.value || exercise.isFetching.value"
      @retry="(workout.refetch(), exercise.refetch())"
    />
    <template v-else>
      <SetList :rows="rows" @select="select" />
      <NumberStepper
        v-model="value"
        :label="t('log.stepper_label', { n: current + 1 })"
        :unit="t('log.reps_unit')"
        :value-text="t('log.reps_value', value)"
        :decrement-label="t('log.decrement')"
        :increment-label="t('log.increment')"
      />
      <SegmentedControl
        v-model="rir"
        :legend="t('log.rir_legend')"
        :options="rirOptions"
      />
      <FormMessage v-if="failed" variant="error">{{
        t(messageKeyOf(failed))
      }}</FormMessage>
      <ActionBar>
        <AppButton variant="primary" large block @click="logSet">{{
          t("log.log_set", { n: current + 1, value })
        }}</AppButton>
      </ActionBar>
    </template>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.log-page {
  @apply flex flex-col gap-6;
}
</style>
