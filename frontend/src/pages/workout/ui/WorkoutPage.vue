<script setup lang="ts">
import { useQuery, useQueryClient } from "@tanstack/vue-query";
import { computed, reactive, ref } from "vue";
import { useI18n } from "vue-i18n";
import { useRoute, useRouter } from "vue-router";
import { exercisesQuery } from "@/entities/exercise";
import { profileQuery } from "@/entities/owner";
import { putSet } from "@/entities/set";
import { deleteWorkout, patchWorkout, workoutQuery } from "@/entities/workout";
import {
  ApiError,
  type FieldError,
  messageKeyOf,
  queryKeys,
  type SetEntry,
  type SetPut,
  type WorkoutExercise,
  type WorkoutPatch,
} from "@/shared/api";
import {
  formatLongDate,
  formatTime,
  icons,
  massValue,
  uuidv7,
} from "@/shared/lib";
import {
  AppButton,
  AppDialog,
  AppPanel,
  AppSkeleton,
  ErrorState,
  FormField,
  FormMessage,
  PageHeader,
  TextInput,
} from "@/shared/ui";
import { workoutSummaryQuery } from "../api/summary";
import { instantFromLocal, localInput, parseMass } from "../model/edit";
import SessionSummary, { type SessionSummaryRow } from "./SessionSummary.vue";
import WorkoutSets, { type WorkoutSetRow } from "./WorkoutSets.vue";

const { t } = useI18n();
const route = useRoute();
const router = useRouter();
const queryClient = useQueryClient();

const workoutId = computed(() => String(route.params.id));
const workout = useQuery(computed(() => workoutQuery(workoutId.value)));
const profile = useQuery(profileQuery);
const queries = [workout, profile];
const units = computed(() => profile.data.value?.unit_system ?? "metric");
const summary = useQuery(computed(() => workoutSummaryQuery(workoutId.value)));

// M-10 for each exercise that has a value; a timed exercise's work sets carry durations (I-07).
const summaryRows = computed<SessionSummaryRow[]>(() => {
  const entries = workout.data.value?.exercises ?? [];
  return (summary.data.value?.items ?? []).flatMap((item, i) => {
    if (item.value === null) return [];
    const timed = entries.some(
      (e) =>
        e.exercise_id === item.exercise_id &&
        e.sets.some((s) => s.duration_ms !== null),
    );
    return [
      {
        id: `${item.exercise_id}-${i}`,
        name: item.name,
        measure: timed ? "time" : "reps",
        value: item.value,
        delta: item.delta,
        isPR: item.is_pr,
      },
    ];
  });
});

// The workout's own zone dates it; the zone is named when it is not the profile's (05, "Workout").
const title = computed(() => {
  const w = workout.data.value;
  return w ? formatLongDate(w.started_at, w.time_zone) : t("workout.eyebrow");
});
const meta = computed(() => {
  const w = workout.data.value;
  const zone = profile.data.value?.time_zone;
  if (!w || !zone) return undefined;
  const time = formatTime(w.started_at, w.time_zone);
  return w.time_zone === zone
    ? time
    : t("workout.time_in_zone", { time, zone: w.time_zone });
});

const bodyweight = computed(() => {
  const g = workout.data.value?.bodyweight_g;
  if (g == null) return t("workout.no_bodyweight");
  const value = new Intl.NumberFormat("en-US", {
    maximumFractionDigits: 1,
  }).format(massValue(g, units.value));
  return units.value === "imperial"
    ? t("workout.mass_imperial", { value })
    : t("workout.mass_metric", { value });
});

// A set in Edit: its PUT body without the measured field, whose value (reps, or seconds when timed)
// the stepper holds; stored is null for an added set.
interface DraftSet {
  id: string;
  entryId: string;
  timed: boolean;
  value: number;
  body: Omit<SetPut, "reps" | "duration_ms">;
  stored: number | null;
}

function measuredOf(d: DraftSet): Pick<SetPut, "reps" | "duration_ms"> {
  return d.timed
    ? { reps: null, duration_ms: d.value * 1000 }
    : { reps: d.value, duration_ms: null };
}

const editing = ref(false);
const draft = reactive({
  startedAt: "",
  notes: "",
  bodyweight: "",
  sets: [] as DraftSet[],
});
const errors = ref<Record<string, string>>({});
const failed = ref<unknown>(null);
const busy = ref(false);
const confirming = ref(false);
// Laterality and measure of each exercise, for the sets Edit adds (I-05).
const exercises = useQuery(
  computed(() => ({ ...exercisesQuery(true), enabled: editing.value })),
);

function exerciseOf(entry: WorkoutExercise) {
  return exercises.data.value?.items.find((e) => e.id === entry.exercise_id);
}

function rowsOf(entry: WorkoutExercise): WorkoutSetRow[] {
  if (!editing.value)
    return entry.sets.map((s) => ({
      id: s.id,
      position: s.position,
      reps: s.reps,
      durationMs: s.duration_ms,
    }));
  return draft.sets
    .filter((d) => d.entryId === entry.id)
    .map((d) => {
      const measured = measuredOf(d);
      return {
        id: d.id,
        position: d.body.position,
        reps: measured.reps,
        durationMs: measured.duration_ms,
      };
    });
}

// A correction resends every stored field, so only the measured one changes (I-11).
function putBody(s: SetEntry): DraftSet["body"] {
  return {
    workout_exercise_id: s.workout_exercise_id,
    position: s.position,
    kind: s.kind,
    load_g: s.load_g,
    side: s.side,
    rir: s.rir,
    completed_at: s.completed_at,
  };
}

function edit(): void {
  const w = workout.data.value;
  if (!w) return;
  draft.startedAt = localInput(w.started_at, w.time_zone);
  draft.notes = w.notes;
  draft.bodyweight =
    w.bodyweight_g === null
      ? ""
      : String(massValue(w.bodyweight_g, units.value));
  draft.sets = w.exercises.flatMap((e) =>
    e.sets.map((s) => {
      const value = s.reps ?? Math.round((s.duration_ms ?? 0) / 1000);
      const timed = s.duration_ms !== null;
      return {
        id: s.id,
        entryId: e.id,
        timed,
        value,
        body: putBody(s),
        stored: value,
      };
    }),
  );
  errors.value = {};
  failed.value = null;
  editing.value = true;
}

function change(id: string, value: number): void {
  const set = draft.sets.find((d) => d.id === id);
  if (set) set.value = value;
}

// A set added after the workout was not logged live, so completed_at is null (04, "Sets").
function addSet(entry: WorkoutExercise): void {
  const mine = draft.sets.filter((d) => d.entryId === entry.id);
  const last = mine.at(-1);
  const unilateral = exerciseOf(entry)?.laterality === "unilateral";
  draft.sets.push({
    id: uuidv7(),
    entryId: entry.id,
    timed: exerciseOf(entry)?.measure === "time",
    value: last?.value ?? 0,
    stored: null,
    body: {
      workout_exercise_id: entry.id,
      position:
        Math.max(
          -1,
          ...entry.sets.map((s) => s.position),
          ...mine.map((d) => d.body.position),
        ) + 1,
      kind: "work",
      load_g: last?.body.load_g ?? null,
      side: last?.body.side ?? (unilateral ? "each" : "none"),
      rir: null,
      completed_at: null,
    },
  });
}

// I-03's instants read as times in the workout's zone (I10-10).
function fieldMessage(f: FieldError, timeZone: string): string {
  const params = { ...f.params };
  for (const key of ["min", "max"] as const)
    if (
      f.code.startsWith("too_") &&
      params[key] &&
      !Number.isNaN(Date.parse(params[key]))
    )
      params[key] = formatTime(params[key], timeZone);
  return t(`api.field.${f.code}`, params);
}

// Set writes and the PATCH go through the outbox in order (R5-14); only what changed is sent.
async function save(): Promise<void> {
  const w = workout.data.value;
  if (!w) return;
  errors.value = {};
  failed.value = null;
  const mass = parseMass(draft.bodyweight, units.value, w.bodyweight_g);
  if ("error" in mass) {
    errors.value = {
      bodyweight_g: t(`api.field.${mass.error.code}`, mass.error.params),
    };
    return;
  }
  const patch: WorkoutPatch = {};
  if (draft.startedAt !== localInput(w.started_at, w.time_zone))
    patch.started_at = instantFromLocal(draft.startedAt, w.time_zone);
  if (draft.notes !== w.notes) patch.notes = draft.notes;
  if (mass.grams !== null && mass.grams !== w.bodyweight_g)
    patch.bodyweight_g = mass.grams;
  const writes: Promise<unknown>[] = draft.sets
    .filter((d) => d.value !== d.stored)
    .map((d) => putSet(d.id, { ...d.body, ...measuredOf(d) }));
  if (Object.keys(patch).length > 0) writes.push(patchWorkout(w.id, patch));

  busy.value = true;
  const results = await Promise.allSettled(writes);
  await queryClient.invalidateQueries({ queryKey: queryKeys.workouts });
  void queryClient.invalidateQueries({ queryKey: queryKeys.exercises });
  void queryClient.invalidateQueries({ queryKey: queryKeys.prefills });
  busy.value = false;
  const refused = results.find((r) => r.status === "rejected");
  if (!refused) {
    editing.value = false;
    return;
  }
  const error: unknown = refused.reason;
  const fields = error instanceof ApiError ? error.fields : [];
  if (fields.length === 0) failed.value = error;
  errors.value = Object.fromEntries(
    fields.map((f) => [f.field, fieldMessage(f, w.time_zone)]),
  );
}

async function remove(): Promise<void> {
  busy.value = true;
  failed.value = null;
  try {
    await deleteWorkout(workoutId.value);
    confirming.value = false;
    await router.push({ name: "today" });
    queryClient.removeQueries({ queryKey: queryKeys.workout(workoutId.value) });
    void queryClient.invalidateQueries({ queryKey: queryKeys.workouts });
    void queryClient.invalidateQueries({ queryKey: queryKeys.exercises });
    void queryClient.invalidateQueries({ queryKey: queryKeys.prefills });
  } catch (error) {
    confirming.value = false;
    failed.value = error;
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <div class="workout-page">
    <PageHeader :eyebrow="t('workout.eyebrow')" :title="title" :meta="meta">
      <template v-if="workout.data.value && !editing" #actions>
        <AppButton variant="secondary" @click="edit">{{
          t("workout.edit")
        }}</AppButton>
      </template>
    </PageHeader>
    <AppPanel v-if="queries.some((q) => q.isPending.value)">
      <AppSkeleton />
    </AppPanel>
    <AppPanel v-else-if="queries.some((q) => q.isError.value)">
      <ErrorState
        :error="queries.find((q) => q.isError.value)?.error.value"
        :busy="queries.some((q) => q.isFetching.value)"
        @retry="queries.forEach((q) => q.refetch())"
      />
    </AppPanel>
    <template v-else-if="workout.data.value">
      <FormMessage v-if="failed" variant="error">{{
        t(messageKeyOf(failed))
      }}</FormMessage>
      <AppPanel
        v-if="!summary.isSuccess.value || summaryRows.length > 0"
        :title="t('workout.summary')"
      >
        <AppSkeleton v-if="summary.isPending.value" />
        <ErrorState
          v-else-if="summary.isError.value"
          :error="summary.error.value"
          :busy="summary.isFetching.value"
          @retry="summary.refetch()"
        />
        <SessionSummary v-else :rows="summaryRows" />
      </AppPanel>
      <AppPanel
        v-for="entry in workout.data.value.exercises"
        :key="entry.id"
        :title="entry.exercise_name"
      >
        <WorkoutSets
          :name="entry.exercise_name"
          :sets="rowsOf(entry)"
          :measure="exerciseOf(entry)?.measure ?? 'reps'"
          :editable="editing && exerciseOf(entry) !== undefined"
          @change="change"
          @add="addSet(entry)"
        />
      </AppPanel>
      <AppPanel :title="t('workout.details')">
        <form v-if="editing" class="workout-page__form" @submit.prevent="save">
          <FormField
            v-slot="field"
            :label="t('workout.start_time')"
            :error="errors.started_at"
          >
            <TextInput
              :id="field.id"
              v-model="draft.startedAt"
              type="datetime-local"
              :aria-describedby="field.describedBy"
              :invalid="field.invalid"
            />
          </FormField>
          <FormField
            v-slot="field"
            :label="t('workout.notes')"
            :error="errors.notes"
          >
            <TextInput
              :id="field.id"
              v-model="draft.notes"
              multiline
              :aria-describedby="field.describedBy"
              :invalid="field.invalid"
            />
          </FormField>
          <FormField
            v-slot="field"
            :label="
              units === 'imperial'
                ? t('workout.bodyweight_imperial')
                : t('workout.bodyweight_metric')
            "
            :error="errors.bodyweight_g"
          >
            <TextInput
              :id="field.id"
              v-model="draft.bodyweight"
              inputmode="decimal"
              :aria-describedby="field.describedBy"
              :invalid="field.invalid"
            />
          </FormField>
          <div class="workout-page__actions">
            <AppButton variant="primary" type="submit" :busy="busy">{{
              t("workout.save")
            }}</AppButton>
            <AppButton variant="ghost" @click="editing = false">{{
              t("workout.cancel")
            }}</AppButton>
          </div>
        </form>
        <dl v-else class="workout-page__details">
          <dt class="workout-page__term">{{ t("workout.notes") }}</dt>
          <dd class="workout-page__notes">
            {{ workout.data.value.notes || t("workout.no_notes") }}
          </dd>
          <dt class="workout-page__term">{{ t("workout.bodyweight") }}</dt>
          <dd class="workout-page__description">{{ bodyweight }}</dd>
        </dl>
      </AppPanel>
      <AppButton
        v-if="!editing"
        class="workout-page__delete"
        variant="ghost"
        @click="confirming = true"
      >
        <svg
          class="workout-page__icon"
          viewBox="0 0 24 24"
          width="20"
          height="20"
          fill="none"
          stroke="currentColor"
          stroke-width="2.3"
          stroke-linecap="round"
          stroke-linejoin="round"
          aria-hidden="true"
        >
          <path v-for="d in icons.trash" :key="d" :d="d" />
        </svg>
        {{ t("workout.delete") }}
      </AppButton>
    </template>
    <AppDialog
      v-model:open="confirming"
      :title="t('workout.delete')"
      :close-label="t('workout.cancel')"
    >
      <p>{{ t("workout.delete_confirm") }}</p>
      <template #actions>
        <AppButton variant="ghost" @click="confirming = false">{{
          t("workout.cancel")
        }}</AppButton>
        <AppButton variant="danger" :busy="busy" @click="remove">{{
          t("workout.delete")
        }}</AppButton>
      </template>
    </AppDialog>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.workout-page {
  @apply flex flex-col gap-8;
}

.workout-page__details {
  @apply grid gap-x-16 gap-y-8;

  grid-template-columns: auto 1fr;
  margin: 0;
}

.workout-page__term {
  @apply text-meta font-body text-muted;
}

.workout-page__description,
.workout-page__notes {
  @apply text-body font-body text-ink;

  margin: 0;
}

.workout-page__notes {
  white-space: pre-line;
}

.workout-page__form {
  @apply flex flex-col gap-20;
}

.workout-page__delete {
  @apply self-start;
}

.workout-page__icon {
  @apply block flex-none;
}

.workout-page__actions {
  @apply flex flex-wrap gap-8;
}
</style>
