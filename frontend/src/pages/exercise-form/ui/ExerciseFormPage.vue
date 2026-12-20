<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { computed, ref, useId, watch } from "vue";
import { useI18n } from "vue-i18n";
import { useRoute, useRouter } from "vue-router";
import {
  exerciseQuery,
  useCreateExercise,
  usePatchExercise,
} from "@/entities/exercise";
import { ApiError, ExerciseCreateSchema, messageKeyOf } from "@/shared/api";
import { formatDuration, useForm } from "@/shared/lib";
import {
  AppBadge,
  AppButton,
  AppPanel,
  AppSkeleton,
  ErrorState,
  FormField,
  FormMessage,
  NumberStepper,
  PageHeader,
  SegmentedControl,
  TextInput,
} from "@/shared/ui";

const { t } = useI18n();
const route = useRoute();
const router = useRouter();
// The edit route carries the id; the new route has none (05, "Information architecture").
const id = computed(() =>
  typeof route.params.id === "string" ? route.params.id : null,
);
const existing = useQuery(
  computed(() => ({
    ...exerciseQuery(id.value ?? ""),
    enabled: id.value !== null,
  })),
);
const createExercise = useCreateExercise();
const patchExercise = usePatchExercise();
const failure = ref<string | null>(null);
const formId = useId();

const { values, errors, busy, submit } = useForm(ExerciseCreateSchema, {
  name: "",
  laterality: "bilateral",
  measure: "reps",
  load_mode: "bodyweight",
  default_sets: 5,
  default_rest_s: 120,
});
watch(
  () => existing.data.value,
  (e) => {
    if (!e) return;
    Object.assign(values, {
      name: e.name,
      laterality: e.laterality,
      measure: e.measure,
      load_mode: e.load_mode,
      default_sets: e.default_sets,
      default_rest_s: e.default_rest_s,
    });
  },
  { immediate: true },
);

const lateralityOptions = computed(() => [
  { value: "bilateral", label: t("exercise_form.bilateral") },
  { value: "unilateral", label: t("exercise_form.unilateral") },
]);
const measureOptions = computed(() => [
  { value: "reps", label: t("exercise_form.reps") },
  { value: "time", label: t("exercise_form.time") },
]);
const loadModeOptions = computed(() => [
  { value: "bodyweight", label: t("exercise_form.bodyweight") },
  { value: "external", label: t("exercise_form.external") },
]);
const sets = computed({
  get: () => values.default_sets ?? 5,
  set: (n: number) => (values.default_sets = n),
});
const rest = computed({
  get: () => values.default_rest_s ?? 120,
  set: (s: number) => (values.default_rest_s = s),
});

async function save() {
  failure.value = null;
  try {
    await submit(async (body) => {
      try {
        if (id.value === null) await createExercise.mutateAsync(body);
        else await patchExercise.mutateAsync({ id: id.value, body });
      } catch (e) {
        if (!nameTaken(e)) throw e;
        errors.value = {
          name: t("exercise_form.name_taken", { name: body.name.trim() }),
        };
        return;
      }
      await router.push({ name: "exercises" });
    });
  } catch (e) {
    failure.value = t(messageKeyOf(e));
  }
}

// A 409 on the name is said with the name itself (05, "Exercise form"; R5-11).
function nameTaken(error: unknown): boolean {
  return (
    error instanceof ApiError &&
    error.code === "conflict" &&
    error.fields.some((f) => f.field === "name")
  );
}

async function setArchived(archived: boolean) {
  if (id.value === null) return;
  failure.value = null;
  try {
    await patchExercise.mutateAsync({ id: id.value, body: { archived } });
    await router.push({ name: "exercises" });
  } catch (e) {
    failure.value = t(messageKeyOf(e));
  }
}
</script>

<template>
  <div class="exercise-form-page">
    <PageHeader
      :eyebrow="t('exercises.title')"
      :title="
        id === null
          ? t('exercise_form.new_title')
          : t('exercise_form.edit_title')
      "
    >
      <template v-if="existing.data.value?.archived" #actions>
        <AppBadge>{{ t("exercises.archived") }}</AppBadge>
      </template>
    </PageHeader>
    <AppPanel v-if="id !== null && existing.isPending.value">
      <AppSkeleton />
    </AppPanel>
    <AppPanel v-else-if="existing.isError.value">
      <ErrorState
        :error="existing.error.value"
        :busy="existing.isFetching.value"
        @retry="existing.refetch()"
      />
    </AppPanel>
    <AppPanel v-else>
      <form
        :id="formId"
        class="exercise-form-page__form"
        novalidate
        @submit.prevent="save"
      >
        <FormMessage v-if="failure">{{ failure }}</FormMessage>
        <FormField
          v-slot="{ id: fieldId, describedBy, invalid }"
          :label="t('exercise_form.name')"
          :error="errors.name"
        >
          <TextInput
            :id="fieldId"
            v-model="values.name"
            required
            :aria-describedby="describedBy"
            :invalid="invalid"
            :disabled="busy"
          />
        </FormField>
        <SegmentedControl
          v-model="values.laterality"
          :legend="t('exercise_form.laterality')"
          :options="lateralityOptions"
        />
        <SegmentedControl
          v-model="values.measure"
          :legend="t('exercise_form.measure')"
          :options="measureOptions"
        />
        <SegmentedControl
          v-model="values.load_mode"
          :legend="t('exercise_form.load_mode')"
          :options="loadModeOptions"
        />
        <div class="exercise-form-page__steppers">
          <NumberStepper
            v-model="sets"
            compact
            :label="t('exercise_form.default_sets')"
            :unit="t('exercise_form.sets_unit')"
            :min="1"
            :max="20"
            :decrement-label="t('exercise_form.fewer_sets')"
            :increment-label="t('exercise_form.more_sets')"
          />
          <NumberStepper
            v-model="rest"
            compact
            :label="t('exercise_form.rest')"
            :unit="t('exercise_form.rest_unit')"
            :display="formatDuration(rest)"
            :value-text="
              t('exercise_form.rest_value', { time: formatDuration(rest) })
            "
            :min="0"
            :max="900"
            :step="15"
            :decrement-label="t('exercise_form.less_rest')"
            :increment-label="t('exercise_form.more_rest')"
          />
        </div>
      </form>
      <template #footer>
        <AppButton
          type="submit"
          variant="primary"
          :form="formId"
          :busy="busy"
        >
          {{
            id === null ? t("exercise_form.create") : t("exercise_form.save")
          }}
        </AppButton>
        <AppButton variant="ghost" :to="{ name: 'exercises' }">
          {{ t("exercise_form.cancel") }}
        </AppButton>
        <AppButton
          v-if="existing.data.value"
          :busy="patchExercise.isPending.value && !busy"
          @click="setArchived(!existing.data.value.archived)"
        >
          {{
            existing.data.value.archived
              ? t("exercise_form.unarchive")
              : t("exercise_form.archive")
          }}
        </AppButton>
      </template>
    </AppPanel>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.exercise-form-page {
  @apply flex flex-col gap-16;
}

.exercise-form-page__form {
  @apply flex flex-col gap-20;
}

.exercise-form-page__steppers {
  @apply grid grid-cols-2 gap-16;
}

@container shell (width < 640px) {
  .exercise-form-page__steppers {
    @apply grid-cols-1;
  }
}
</style>
