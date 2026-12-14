<script setup lang="ts">
import { nextTick, ref, useTemplateRef } from "vue";
import { useI18n } from "vue-i18n";
import { z } from "zod";
import { ApiError, ChangePasswordRequestSchema } from "@/shared/api";
import { useForm } from "@/shared/lib";
import { AppButton, FormField, FormMessage, TextInput } from "@/shared/ui";
import { changePassword } from "../api/changePassword";

defineProps<{ submitLabel: string }>();
const emit = defineEmits<{ changed: [] }>();
const { t } = useI18n();

const schema = ChangePasswordRequestSchema.extend({
  confirm_password: z.string(),
}).refine((v) => v.new_password === v.confirm_password, {
  path: ["confirm_password"],
  message: t("change_password.mismatch"),
});
const empty = { current_password: "", new_password: "", confirm_password: "" };
const { values, errors, busy, submit } = useForm(schema, empty);
const failure = ref<string | null>(null);
const message = useTemplateRef("message");

async function send() {
  failure.value = null;
  let changed = false;
  try {
    await submit(async ({ current_password, new_password }) => {
      await changePassword({ current_password, new_password });
      changed = true;
    });
  } catch (e) {
    if (e instanceof ApiError && e.code === "invalid_credentials")
      errors.value = { current_password: t("change_password.wrong_current") };
    else
      failure.value = t(
        e instanceof ApiError ? e.messageKey : "api.error.internal",
      );
  }
  if (changed) {
    Object.assign(values, empty);
    emit("changed");
    return;
  }
  failure.value ??= t("api.error.validation_failed");
  await nextTick();
  message.value?.focus();
}
</script>

<template>
  <form class="change-password" novalidate @submit.prevent="send">
    <FormMessage v-if="failure" ref="message">{{ failure }}</FormMessage>
    <FormField
      v-slot="{ id, describedBy, invalid }"
      :label="t('change_password.current')"
      :error="errors.current_password"
    >
      <TextInput
        :id="id"
        v-model="values.current_password"
        type="password"
        autocomplete="current-password"
        required
        :aria-describedby="describedBy"
        :invalid="invalid"
        :disabled="busy"
      />
    </FormField>
    <FormField
      v-slot="{ id, describedBy, invalid }"
      :label="t('change_password.new')"
      :hint="t('setup.password_hint')"
      :error="errors.new_password"
    >
      <TextInput
        :id="id"
        v-model="values.new_password"
        type="password"
        autocomplete="new-password"
        required
        :aria-describedby="describedBy"
        :invalid="invalid"
        :disabled="busy"
      />
    </FormField>
    <FormField
      v-slot="{ id, describedBy, invalid }"
      :label="t('change_password.confirm')"
      :error="errors.confirm_password"
    >
      <TextInput
        :id="id"
        v-model="values.confirm_password"
        type="password"
        autocomplete="new-password"
        required
        :aria-describedby="describedBy"
        :invalid="invalid"
        :disabled="busy"
      />
    </FormField>
    <AppButton type="submit" variant="primary" block :busy="busy">
      {{ submitLabel }}
    </AppButton>
  </form>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.change-password {
  @apply flex flex-col gap-4;
}
</style>
