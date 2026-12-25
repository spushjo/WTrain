<script setup lang="ts">
import { useQuery, useQueryClient } from "@tanstack/vue-query";
import { type ComponentPublicInstance, computed, nextTick, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import { useRoute, useRouter } from "vue-router";
import { exerciseQuery, exercisesQuery } from "@/entities/exercise";
import { profileQuery } from "@/entities/owner";
import { putSet } from "@/entities/set";
import {
  patchWorkout,
  putWorkoutExercise,
  workoutQuery,
} from "@/entities/workout";
import { ExercisePicker } from "@/features/pick-exercise";
import {
  type ActiveWorkout,
  type Exercise,
  messageKeyOf,
  queryKeys,
  type SetEntry,
  type SetPut,
  useOutbox,
  type Workout,
  type WorkoutExercise,
} from "@/shared/api";
import {
  formatDuration,
  formatMass,
  formatValue,
  gramsOf,
  loadStep,
  massValue,
  useAnnouncer,
  uuidv7,
} from "@/shared/lib";
import {
  ActionBar,
  AppButton,
  AppPanel,
  AppSkeleton,
  ErrorState,
  FormMessage,
  NumberStepper,
  PageHeader,
  SegmentedControl,
} from "@/shared/ui";
import { prefillQuery } from "../api/prefill";
import {
  loadToSend,
  measured,
  type SetStart,
  setRows,
  startSet,
} from "../model/prefill";
import {
  asEntry,
  asSaved,
  type LoggedSet,
  queuedEntries,
  queuedSets,
  withQueued,
  withQueuedEntries,
} from "../model/queued";
import { useRestTimer } from "../model/useRestTimer";
import RestTimer from "./RestTimer.vue";
import SetList from "./SetList.vue";

const { t } = useI18n();
const route = useRoute();
const router = useRouter();
const queryClient = useQueryClient();
const { announce } = useAnnouncer();
const outbox = useOutbox();

const workoutId = computed(() => String(route.params.id));
const workout = useQuery(computed(() => workoutQuery(workoutId.value)));
const exercises = useQuery(exercisesQuery(false));
// An exercise added offline shows from the outbox until the server has it (ADR-0007).
const added = computed(() => queuedEntries(outbox.status, workoutId.value));
const nameOf = (exerciseId: string) =>
  exercises.data.value?.items.find((e) => e.id === exerciseId)?.name ?? "";
const entries = computed(() =>
  withQueuedEntries(workout.data.value?.exercises ?? [], added.value, nameOf),
);
// The query string names the exercise being logged, else the latest added (05, "Log session").
const entry = computed(
  () =>
    entries.value.find((e) => e.id === route.query.exercise) ??
    entries.value.at(-1),
);
const chosen = computed({
  get: () => entry.value?.id ?? "",
  set: (id: string) => void router.replace({ query: { exercise: id } }),
});
const entryOptions = computed(() =>
  entries.value.map((e) => ({ value: e.id, label: e.exercise_name })),
);
// The picker offers each exercise once per workout.
const offered = computed(() =>
  (exercises.data.value?.items ?? []).filter(
    (e) => !entries.value.some((x) => x.exercise_id === e.id),
  ),
);
const picking = ref(false);
// Read while there is signal, so an exercise switched to or added without it opens from the cache (I20-4).
watch(
  () => exercises.data.value?.items ?? [],
  (list) =>
    list.forEach((e) => {
      void queryClient.prefetchQuery({
        ...prefillQuery(e.id),
        staleTime: Infinity,
      });
      void queryClient.prefetchQuery({
        ...exerciseQuery(e.id),
        staleTime: Infinity,
      });
    }),
  { immediate: true },
);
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
const profile = useQuery(profileQuery);
const units = computed(() => profile.data.value?.unit_system ?? "metric");
const queries = [workout, exercise, prefill, profile];

// How the exercise is done decides what a set records (01, "set_entry"; I-05 to I-08).
const timed = computed(() => exercise.data.value?.measure === "time");
const external = computed(() => exercise.data.value?.load_mode === "external");
const unilateral = computed(
  () => exercise.data.value?.laterality === "unilateral",
);
const measure = computed(() => exercise.data.value?.measure ?? "reps");

// The outbox's sets over the server's: a set logged offline or refused still has its row (ADR-0007).
const queuedAll = computed(() =>
  queuedSets(
    outbox.status,
    entries.value.map((e) => e.id),
  ),
);
const queued = computed(() =>
  queuedAll.value.filter((q) => q.workout_exercise_id === entry.value?.id),
);
const logged = computed(() =>
  withQueued(entry.value?.sets ?? [], queued.value),
);
const next = computed(() =>
  logged.value.reduce((n, s) => Math.max(n, s.position + 1), 0),
);
// A tapped logged set, open for correction; otherwise the next set is current.
const editing = ref<LoggedSet | null>(null);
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
const stepper = ref<ComponentPublicInstance>();
const bar = ref<ComponentPublicInstance>();
// On a small phone the bar, taller while the owner rests, would cover the stepper of the open set.
function covered(): number {
  if (!stepper.value || !bar.value) return 0;
  return (
    stepper.value.$el.getBoundingClientRect().bottom -
    bar.value.$el.getBoundingClientRect().top
  );
}
function uncover(): void {
  if (covered() > 0) scrollBy({ top: covered() + 8 });
}
watch(
  [stepper, bar, current, () => entry.value?.id, () => timer.visible],
  uncover,
  { flush: "post" },
);
// The banner moves the page down in a browser without scroll anchoring; one scrolled away stays so.
watch(
  () => outbox.status.connection,
  async () => {
    if (covered() > 0) return;
    await nextTick();
    uncover();
  },
  { flush: "sync" },
);
const busy = ref(false);
// value is reps, or seconds when timed; load is in the profile's kg or lb, startLoad in grams.
const value = ref(0);
const load = ref(0);
const startLoad = ref<number | null>(null);
const side = ref("none");

function begin(start: SetStart): void {
  value.value = start.value;
  startLoad.value = start.loadG;
  load.value = start.loadG === null ? 0 : massValue(start.loadG, units.value);
  side.value = start.side;
}

function beginNext(): void {
  begin(
    startSet(
      prefill.data.value,
      logged.value,
      next.value,
      unilateral.value ? "each" : "none",
    ),
  );
}

// Sources compared one by one: a refetched workout must not move a stepper being adjusted.
watch(
  [
    () => entry.value?.id,
    () => prefill.data.value !== undefined,
    () => exercise.data.value !== undefined,
    () => profile.data.value !== undefined,
  ],
  beginNext,
);
const rir = ref("skip");
// Another exercise continues at its own next set.
watch(
  () => entry.value?.id,
  () => {
    editing.value = null;
    adding.value = false;
    rir.value = "skip";
  },
);
const failed = ref<unknown>(null);

const sideOptions = computed(() => [
  { value: "each", label: t("log.side_each") },
  { value: "left", label: t("log.side_left") },
  { value: "right", label: t("log.side_right") },
]);

// 05, "Measure": a timed value reads m:ss under the _time keys.
const eyebrow = computed(() =>
  target.value
    ? formatValue(target.value.target_total, measure.value, {
        reps: (total) => t("log.eyebrow", { total }),
        time: (total) => t("log.eyebrow_time", { total }),
      })
    : t("log.title"),
);
const logLabel = computed(() =>
  formatValue(value.value, measure.value, {
    reps: (value) => t("log.log_set", { n: current.value + 1, value }),
    time: (value) => t("log.log_set_time", { n: current.value + 1, value }),
  }),
);
// The hint names no unit, so both measures share its key (05, "Measure").
const hint = computed(() => {
  if (!target.value) return undefined;
  const say = (total: string) => t("log.stepper_hint", { total });
  return formatValue(target.value.last_value, measure.value, {
    reps: say,
    time: say,
  });
});
const loadText = computed(() => {
  const value = formatMass(gramsOf(load.value, units.value), units.value);
  return units.value === "imperial"
    ? t("log.load_imperial", { value })
    : t("log.load_metric", { value });
});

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
        (set) => queued.value.findLast((q) => q.id === set.id)?.state ?? null,
      )
    : [],
);

function select(position: number): void {
  const set = logged.value.find((s) => s.position === position);
  if (!set) return;
  editing.value = set;
  begin({
    value: measured(set) ?? 0,
    loadG: set.load_g,
    side: set.side,
  });
  rir.value = set.rir === null ? "skip" : String(set.rir);
}

// The set shows at once from the outbox, "Waiting to sync" until sent and "Not saved" if refused.
async function logSet(): Promise<void> {
  if (!entry.value || !exercise.data.value) return;
  const corrected = editing.value;
  const id = corrected?.id ?? uuidv7();
  const body: SetPut = {
    workout_exercise_id: entry.value.id,
    position: current.value,
    kind: corrected?.kind ?? "work",
    reps: timed.value ? null : value.value,
    duration_ms: timed.value ? value.value * 1000 : null,
    load_g: loadToSend(
      load.value,
      startLoad.value,
      units.value,
      external.value,
    ),
    side: side.value,
    rir: rir.value === "skip" ? null : Number(rir.value),
    completed_at: corrected ? corrected.completed_at : new Date().toISOString(),
  };
  // Cached too, so the Workout screen shows it if the owner finishes before it is sent.
  keep(asSaved({ ...body, id }, new Date().toISOString()));
  const saved = putSet(id, body);
  if (!corrected) timer.start(restTarget.value, body.position + 1);
  editing.value = null;
  adding.value = false;
  beginNext();
  rir.value = "skip";
  failed.value = null;
  try {
    await saved;
    void announce(t("log.saved", { n: body.position + 1 }));
  } catch (error) {
    failed.value = error;
  }
}

// A write that left the outbox, even one queued before a reload, is refetched; one sent unrefused
// stays cached until the server's copy arrives, and a refused one keeps its row from the outbox.
function leftOutbox<T extends { seq: number; state: string }>(
  now: readonly T[],
  before: readonly T[],
): { left: T[]; sent: T[] } {
  const left = before.filter(
    (b) =>
      b.state === "pending" &&
      !now.some((n) => n.seq === b.seq && n.state === "pending"),
  );
  return { left, sent: left.filter((b) => !now.some((n) => n.seq === b.seq)) };
}

watch(added, (now, before) => {
  const { left, sent } = leftOutbox(now, before);
  if (left.length === 0) return;
  sent.forEach((e) => keepEntry(asEntry(e, nameOf(e.exercise_id))));
  void queryClient.invalidateQueries({
    queryKey: queryKeys.workout(workoutId.value),
  });
});

watch(queuedAll, (now, before) => {
  const { left, sent } = leftOutbox(now, before);
  if (left.length === 0) return;
  const at = new Date().toISOString();
  sent.forEach((set) => keep(asSaved(set, at)));
  void queryClient.invalidateQueries({
    queryKey: queryKeys.workout(workoutId.value),
  });
  void queryClient.invalidateQueries({ queryKey: queryKeys.exercises });
});

function retry(position: number): void {
  const set = queued.value.findLast(
    (q) => q.position === position && q.state === "failed",
  );
  if (set) outbox.retry(set.seq);
}

function addSet(): void {
  adding.value = true;
  beginNext();
}

// Shown at once from the outbox and the cache, as a set is; its sets follow it in order (ADR-0007).
async function addExercise(exercise: Exercise): Promise<void> {
  const id = uuidv7();
  const body = {
    workout_id: workoutId.value,
    exercise_id: exercise.id,
    position: entries.value.reduce((n, e) => Math.max(n, e.position + 1), 0),
  };
  keepEntry(asEntry({ ...body, id }, exercise.name));
  const saved = putWorkoutExercise(id, body);
  chosen.value = id;
  failed.value = null;
  try {
    await saved;
  } catch (error) {
    failed.value = error;
  }
}

// Waits for the PATCH online, as starting waits for its PUTs (I15-8); the rest ends with the workout (I18-4).
async function finish(): Promise<void> {
  busy.value = true;
  failed.value = null;
  try {
    const ended = patchWorkout(workoutId.value, {
      ended_at: new Date().toISOString(),
    });
    // Offline the PATCH waits in the outbox, and the workout opens from the cache (I19-5).
    if (outbox.status.connection === "offline") void ended.catch(() => {});
    else await ended;
    timer.close();
    // Today must not offer it again, even if its refetch gets no answer.
    queryClient.setQueryData<ActiveWorkout>(queryKeys.activeWorkout, {
      workout: null,
    });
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

// Puts the workout exercise into the cached workout unless it is there.
function keepEntry(kept: WorkoutExercise): void {
  queryClient.setQueryData<Workout>(
    queryKeys.workout(workoutId.value),
    (w) =>
      w &&
      (w.exercises.some((e) => e.id === kept.id)
        ? w
        : { ...w, exercises: [...w.exercises, kept] }),
  );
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
      compact
      :eyebrow="eyebrow"
      :title="entry?.exercise_name ?? t('log.title')"
    >
      <template #actions>
        <AppButton
          variant="secondary"
          small
          on-header
          :busy="busy"
          :disabled="!workout.data.value"
          @click="finish"
        >{{ t("log.finish") }}</AppButton
        >
      </template>
    </PageHeader>
    <AppPanel v-if="queries.some((q) => q.isPending.value)" joined>
      <AppSkeleton />
    </AppPanel>
    <AppPanel v-else-if="queries.some((q) => q.isLoadingError.value)" joined>
      <ErrorState
        :error="queries.find((q) => q.isLoadingError.value)?.error.value"
        :busy="queries.some((q) => q.isFetching.value)"
        @retry="queries.forEach((q) => q.refetch())"
      />
    </AppPanel>
    <template v-else>
      <AppPanel v-if="entries.length > 1" joined>
        <SegmentedControl
          v-model="chosen"
          :legend="t('log.exercise_legend')"
          :options="entryOptions"
        />
      </AppPanel>
      <AppPanel :joined="entries.length <= 1">
        <SetList
          :key="entry?.id"
          :rows="rows"
          :measure="measure"
          :load-mode="exercise.data.value?.load_mode ?? 'bodyweight'"
          :unit-system="units"
          @select="select"
          @retry="retry"
        />
      </AppPanel>
      <AppPanel v-if="!finishing">
        <NumberStepper
          v-if="timed"
          ref="stepper"
          v-model="value"
          :label="t('log.stepper_label_time', { n: current + 1 })"
          :target="hint"
          :display="formatDuration(value)"
          :value-text="formatDuration(value)"
          :step="5"
          :max="86_400"
          :decrement-label="t('log.decrement_time')"
          :increment-label="t('log.increment_time')"
        />
        <NumberStepper
          v-else
          ref="stepper"
          v-model="value"
          :label="t('log.stepper_label', { n: current + 1 })"
          :target="hint"
          :unit="t('log.reps_unit')"
          :value-text="t('log.reps_value', value)"
          :decrement-label="t('log.decrement')"
          :increment-label="t('log.increment')"
        />
        <SegmentedControl
          v-if="unilateral"
          v-model="side"
          class="log-page__control"
          :legend="t('log.side_legend')"
          :options="sideOptions"
        />
        <NumberStepper
          v-model="load"
          class="log-page__control"
          :label="external ? t('log.load_label') : t('log.added_load_label')"
          :unit="
            units === 'imperial' ? t('log.unit_imperial') : t('log.unit_metric')
          "
          :display="formatMass(gramsOf(load, units), units)"
          :value-text="loadText"
          :step="loadStep(units)"
          :max="massValue(1_000_000, units)"
          :decrement-label="t('log.load_decrement')"
          :increment-label="t('log.load_increment')"
          compact
        />
        <SegmentedControl
          v-model="rir"
          :legend="t('log.rir_legend')"
          tight
          :options="rirOptions"
        />
      </AppPanel>
      <FormMessage v-if="failed" class="log-page__message" variant="error">{{
        t(messageKeyOf(failed))
      }}</FormMessage>
      <ActionBar ref="bar">
        <RestTimer
          v-if="timer.visible"
          :after-set="timer.afterSet"
          :remaining="timer.remaining"
          :done="timer.done"
          @add="timer.add(30)"
          @skip="timer.close()"
        />
        <AppButton
          v-if="finishing"
          variant="primary"
          large
          block
          :busy="busy"
          @click="finish"
        >{{
          entries.length > 1
            ? t("log.finish_workout")
            : t("log.finish_exercise", {
              name: entry?.exercise_name.toLocaleLowerCase(),
            })
        }}</AppButton
        >
        <AppButton v-else variant="primary" large block @click="logSet">{{
          logLabel
        }}</AppButton>
        <template v-if="finishing" #secondary>
          <AppButton variant="secondary" large block @click="addSet">{{
            t("log.add_set")
          }}</AppButton>
          <AppButton
            v-if="offered.length > 0"
            variant="secondary"
            large
            block
            @click="picking = true"
          >{{ t("log.add_exercise") }}</AppButton
          >
        </template>
      </ActionBar>
      <ExercisePicker
        v-model:open="picking"
        :exercises="offered"
        @pick="addExercise"
      />
    </template>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

/* The page header and the action bar stick inside main, next to the shell's banner. */
.log-page {
  @apply contents;
}

/* As far from the next control as the large stepper is. */
.log-page__control {
  @apply mb-2;
}

.log-page__message {
  @apply mx-4 sm:mx-0;
}
</style>
