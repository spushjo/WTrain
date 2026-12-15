import type { Exercise } from "@/shared/api";

type Translate = (key: string, params?: Record<string, unknown>) => string;

// How an exercise is done and counted, in words ("One side at a time · reps"); keys are literal (I7-4).
export function methodWords(
  exercise: Pick<Exercise, "laterality" | "measure">,
  t: Translate,
): string {
  return t("exercises.method", {
    laterality:
      exercise.laterality === "unilateral"
        ? t("exercises.unilateral")
        : t("exercises.bilateral"),
    measure:
      exercise.measure === "time" ? t("exercises.time") : t("exercises.reps"),
  });
}
