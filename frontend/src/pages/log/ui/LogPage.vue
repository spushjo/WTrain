<script setup lang="ts">
import { useQuery, useQueryClient } from "@tanstack/vue-query";
import { storeToRefs } from "pinia";
import { computed, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import { useRoute, useRouter } from "vue-router";
import { exerciseQuery } from "@/entities/exercise";
import { putSet } from "@/entities/set";
import { patchWorkout, workoutQuery } from "@/entities/workout";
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
import { prefillQuery } from "../api/prefill";
import { setRows, startValue } from "../model/prefill";
import { useRestTimer } from "../model/useRestTimer";
import RestTimer from "./RestTimer.vue";
import SetList from "./SetList.vue";

const { t } = useI18n();
const route = useRoute();
const router = useRouter();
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
const prefill = useQuery(
  computed(() => ({
    ...prefillQuery(entry.value?.exercise_id ?? ""),
    enabled: entry.value !== undefined,
  })),
);
const target = computed(() => prefill.data.value?.target ?? null);
const timer = useRestTimer();
// The workout exercise's own rest, else the exercise's default that the prefill carries (01).
const restTarget = computed(
  () => entry.value?.rest_target_s ?? prefill.data.value?.rest_target_s ?? 0,
);
const queries = [workout, exercise, prefill];

const logged = computed(() => entry.value?.sets ?? []);
const next = computed(() =>
  logged.value.reduce((n, s) => Math.max(n, s.position + 1), 0),
);
// A tapped logged set, open for correction; otherwise the next set is current.
const editing = ref<SetEntry | null>(null);
const current = computed(() => editing.value?.position ?? next.value);
// Once the plan is logged the owner finishes, unless "Add another set" opened one past it (05).
const adding = ref(false);
const finishing = computed(
  () =>
    !editing.value &&
    !adding.value &&
    prefill.data.value !== undefined &&
    next.value >= prefill.data.value.sets.length,
);
const busy = ref(false);
const value = ref(0);
// Two sources, compared one by one: a refetched workout must not move a stepper being adjusted.
watch([() => entry.value?.id, () => prefill.data.value !== undefined], () => {
  value.value = startValue(prefill.data.value, logged.value, next.value);
});
const rir = ref("skip");
const failed = ref<unknown>(null);

const rirOptions = computed(() => [
  { value: "skip", label: t("log.rir_skip") },
  ...["0", "1", "2", "3"].map((n) => ({ value: n, label: n })),
  { value: "4", label: t("log.rir_most") },
]);

const rows = computed(() =>
  prefill.data.value
    ? setRows(
        prefill.data.value,
        logged.value,
        finishing.value ? null : current.value,
        (set) => pending.value.some((e) => e.path === `sets/${set.id}`),
      )
    : [],
);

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
  const planned = prefill.data.value?.sets[current.value];
  const id = corrected?.id ?? uuidv7();
  const body: SetPut = {
    workout_exercise_id: entry.value.id,
    position: current.value,
    kind: corrected?.kind ?? "work",
    reps: value.value,
    duration_ms: null,
    load_g: corrected?.load_g ?? null,
    side:
      corrected?.side ??
      planned?.side ??
      (exercise.data.value.laterality === "unilateral" ? "each" : "none"),
    rir: rir.value === "skip" ? null : Number(rir.value),
    completed_at: corrected ? corrected.completed_at : new Date().toISOString(),
  };
  const now = new Date().toISOString();
  keep({ ...body, id, created_at: now, updated_at: now });
  if (!corrected) timer.start(restTarget.value, body.position + 1);
  editing.value = null;
  adding.value = false;
  value.value = startValue(prefill.data.value, logged.value, next.value);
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

function addSet(): void {
  adding.value = true;
  value.value = startValue(prefill.data.value, logged.value, next.value);
}

// Waits for the PATCH, as starting waits for its PUTs (I15-8); the rest ends with the workout (I18-4).
async function finish(): Promise<void> {
  busy.value = true;
  failed.value = null;
  try {
    await patchWorkout(workoutId.value, { ended_at: new Date().toISOString() });
    timer.close();
    void queryClient.invalidateQueries({ queryKey: queryKeys.workouts });
    // Finished, the workout is history that the next plan of its exercise starts from.
    void queryClient.invalidateQueries({ queryKey: queryKeys.prefills });
    await router.push({ name: "workout", params: { id: workoutId.value } });
  } catch (error) {
    failed.value = error;
  } finally {
    busy.value = false;
  }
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
      :eyebrow="
        target
          ? t('log.eyebrow', { total: target.target_total })
          : t('log.title')
      "
      :title="entry?.exercise_name ?? t('log.title')"
    >
      <template #actions>
        <AppButton
          variant="ghost"
          :busy="busy"
          :disabled="!workout.data.value"
          @click="finish"
          >{{ t("log.finish") }}</AppButton
        >
      </template>
    </PageHeader>
    <AppSkeleton v-if="queries.some((q) => q.isPending.value)" />
    <ErrorState
      v-else-if="queries.some((q) => q.isError.value)"
      :message="
        t(messageKeyOf(queries.find((q) => q.isError.value)?.error.value))
      "
      :busy="queries.some((q) => q.isFetching.value)"
      @retry="queries.forEach((q) => q.refetch())"
    />
    <template v-else>
      <SetList :rows="rows" @select="select" />
      <NumberStepper
        v-if="!finishing"
        v-model="value"
        :label="t('log.stepper_label', { n: current + 1 })"
        :target="
          target
            ? t('log.stepper_hint', { total: target.last_value })
            : undefined
        "
        :unit="t('log.reps_unit')"
        :value-text="t('log.reps_value', value)"
        :decrement-label="t('log.decrement')"
        :increment-label="t('log.increment')"
      />
      <SegmentedControl
        v-if="!finishing"
        v-model="rir"
        :legend="t('log.rir_legend')"
        :options="rirOptions"
      />
      <RestTimer
        v-if="timer.visible"
        :after-set="timer.afterSet"
        :remaining="timer.remaining"
        :done="timer.done"
        @add="timer.add(30)"
        @skip="timer.close()"
      />
      <FormMessage v-if="failed" variant="error">{{
        t(messageKeyOf(failed))
      }}</FormMessage>
      <ActionBar>
        <template v-if="finishing">
          <AppButton
            variant="primary"
            large
            block
            :busy="busy"
            @click="finish"
            >{{
              t("log.finish_exercise", {
                name: entry?.exercise_name.toLocaleLowerCase(),
              })
            }}</AppButton
          >
          <AppButton variant="secondary" large block @click="addSet">{{
            t("log.add_set")
          }}</AppButton>
        </template>
        <AppButton v-else variant="primary" large block @click="logSet">{{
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
