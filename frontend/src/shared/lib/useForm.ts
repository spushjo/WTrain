import { reactive, ref } from "vue";
import type { z } from "zod";
import type { FieldError } from "@/shared/api";
import { i18n } from "@/shared/i18n";

const { t } = i18n.global;

// A form over a generated request schema (ADR-0013): the schema's and the server's field errors read the same.
export function useForm<S extends z.ZodType<object, object>>(
  schema: S,
  initial: z.input<S>,
) {
  const values = reactive({ ...initial });
  const errors = ref<Record<string, string>>({});
  const busy = ref(false);

  async function submit(send: (body: z.output<S>) => Promise<void>) {
    const parsed = schema.safeParse(values);
    if (!parsed.success) {
      errors.value = issueMessages(parsed.error.issues);
      return;
    }
    errors.value = {};
    busy.value = true;
    try {
      await send(parsed.data);
    } catch (error) {
      const fields = fieldsOf(error);
      if (!fields.length) throw error;
      errors.value = Object.fromEntries(
        fields.map((f) => [f.field, t(`api.field.${f.code}`, f.params)]),
      );
    } finally {
      busy.value = false;
    }
  }

  return { values, errors, busy, submit };
}

// Zod's issues in the server's field codes, so both read as api.field.<code>; a refinement brings its own message.
// An empty string under a minimum of 1 is what the server calls required.
function issueMessages(issues: z.core.$ZodIssue[]): Record<string, string> {
  const messages: Record<string, string> = {};
  for (const issue of issues) {
    const field = String(issue.path[0]);
    if (field in messages) continue;
    if (issue.code === "custom") messages[field] = issue.message;
    else if (
      issue.code === "too_small" &&
      issue.origin === "string" &&
      issue.minimum === 1
    )
      messages[field] = t("api.field.required");
    else if (issue.code === "too_small" && issue.origin === "string")
      messages[field] = t("api.field.too_short", { min: issue.minimum });
    else if (issue.code === "too_big" && issue.origin === "string")
      messages[field] = t("api.field.too_long", { max: issue.maximum });
    else messages[field] = t("api.field.invalid_format");
  }
  return messages;
}

function fieldsOf(error: unknown): FieldError[] {
  if (typeof error !== "object" || error === null || !("fields" in error))
    return [];
  return Array.isArray(error.fields) ? (error.fields as FieldError[]) : [];
}
