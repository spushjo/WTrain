<script setup lang="ts">
import { useMutation, useQueryClient } from "@tanstack/vue-query";
import { computed, nextTick, ref, useTemplateRef } from "vue";
import { useI18n } from "vue-i18n";
import { useRoute, useRouter } from "vue-router";
import { rememberMe } from "@/entities/owner";
import { ApiError, queryKeys, useOutbox } from "@/shared/api";
import {
  AppButton,
  AppForm,
  FormField,
  FormMessage,
  TextInput,
} from "@/shared/ui";
import { logIn } from "../api/login";
import { safeNext } from "../model/next";

const { t } = useI18n();
const route = useRoute();
const router = useRouter();
const queryClient = useQueryClient();
const outbox = useOutbox();

const username = ref("");
const password = ref("");
const passwordShown = ref(false);
// The guard lands here offline when no Me was kept (05, "Information architecture").
const error = ref<string | null>(navigator.onLine ? null : t("login.offline"));
const message = useTemplateRef("message");

const login = useMutation({
  mutationFn: logIn,
  onSuccess: async (me) => {
    queryClient.setQueryData(queryKeys.me, rememberMe(me));
    outbox.wake();
    await router.replace(safeNext(route.query.next) ?? { name: "today" });
  },
  onError: async (e) => {
    error.value = errorText(e);
    await nextTick();
    message.value?.focus();
  },
});
const busy = computed(() => login.isPending.value);

function errorText(e: unknown): string {
  if (e instanceof TypeError) return t("login.offline");
  if (!(e instanceof ApiError)) return t("api.error.internal");
  if (e.code === "invalid_credentials") return t("errors.invalid_credentials");
  if (e.code === "rate_limited" && e.retryAfterSeconds !== null)
    return t("errors.rate_limited", { seconds: e.retryAfterSeconds });
  return t(e.messageKey);
}

function submit() {
  error.value = null;
  login.mutate({ username: username.value, password: password.value });
}
</script>

<template>
  <div class="login">
    <section class="login__panel">
      <h1 class="login__title">{{ t("login.title") }}</h1>
      <AppForm @submit.prevent="submit">
        <FormMessage v-if="error" ref="message">{{ error }}</FormMessage>
        <FormField v-slot="{ id }" :label="t('login.username')">
          <TextInput
            :id="id"
            v-model="username"
            autocomplete="username"
            autocapitalize="none"
            spellcheck="false"
            required
            :disabled="busy"
          />
        </FormField>
        <FormField v-slot="{ id }" :label="t('login.password')">
          <TextInput
            :id="id"
            v-model="password"
            :type="passwordShown ? 'text' : 'password'"
            autocomplete="current-password"
            required
            :disabled="busy"
            :action="
              passwordShown ? t('login.hide_password') : t('login.show_password')
            "
            @action="passwordShown = !passwordShown"
          />
        </FormField>
        <AppButton type="submit" variant="primary" large block :busy="busy">
          {{ t("login.submit") }}
        </AppButton>
      </AppForm>
    </section>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.login {
  @apply flex flex-1 flex-col sm:items-center sm:justify-center sm:pb-15;
}

.login__panel {
  @apply flex flex-col gap-5 bg-surface px-4 py-5 sm:w-96 sm:rounded-panel sm:px-5;

  corner-shape: superellipse(1.3);
}

.login__title {
  @apply text-xl font-medium text-ink;
}
</style>
