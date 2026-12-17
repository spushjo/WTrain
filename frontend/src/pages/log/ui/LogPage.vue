<script setup lang="ts">
import { useQuery, useQueryClient } from "@tanstack/vue-query";
import { storeToRefs } from "pinia";
import { computed, ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import { useRoute, useRouter } from "vue-router";
import { exerciseQuery } from "@/entities/exercise";
import { profileQuery } from "@/entities/owner";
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
        (set) => pending.value.some((e) => e.path === `sets/${set.id}`),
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

// The set shows at once and the write goes through the outbox; its row reads "Waiting to sync" until sent.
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
  const now = new Date().toISOString();
  keep({ ...body, id, created_at: now, updated_at: now });
  if (!corrected) timer.start(restTarget.value, body.position + 1);
  editing.value = null;
  adding.value = false;
  beginNext();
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
  beginNext();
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
      :eyebrow="eyebrow"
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
      <SetList
        :rows="rows"
        :measure="measure"
        :load-mode="exercise.data.value?.load_mode ?? 'bodyweight'"
        :unit-system="units"
        @select="select"
      />
      <template v-if="!finishing">
        <NumberStepper
          v-if="timed"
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
          :legend="t('log.side_legend')"
          :options="sideOptions"
        />
        <NumberStepper
          v-model="load"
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
      </template>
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
          logLabel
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
