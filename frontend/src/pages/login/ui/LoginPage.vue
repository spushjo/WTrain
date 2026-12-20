<script setup lang="ts">
import { useMutation, useQueryClient } from "@tanstack/vue-query";
import { computed, nextTick, ref, useTemplateRef } from "vue";
import { useI18n } from "vue-i18n";
import { useRoute, useRouter } from "vue-router";
import { rememberMe } from "@/entities/owner";
import { ApiError, queryKeys } from "@/shared/api";
import {
  AppButton,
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
    <div class="login__panel">
      <span class="login__brand">{{ t("app.name") }}</span>
      <h1 class="login__title">{{ t("login.title") }}</h1>
      <form class="login__form" @submit.prevent="submit">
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
          <div class="login__password">
            <TextInput
              :id="id"
              v-model="password"
              :type="passwordShown ? 'text' : 'password'"
              autocomplete="current-password"
              required
              trailing
              :disabled="busy"
            />
            <AppButton
              class="login__toggle"
              variant="ghost"
              small
              :aria-pressed="passwordShown"
              @click="passwordShown = !passwordShown"
            >
              {{
                passwordShown
                  ? t("login.hide_password")
                  : t("login.show_password")
              }}
            </AppButton>
          </div>
        </FormField>
        <AppButton type="submit" variant="primary" large block :busy="busy">
          {{ t("login.submit") }}
        </AppButton>
      </form>
    </div>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.login {
  @apply grid justify-items-center bg-bg;

  min-height: 100%;
  padding: var(--layout-overlay-top) var(--spacing-16) var(--spacing-16);
}

.login__panel {
  @apply flex flex-col items-center gap-16 rounded-island bg-surface;

  width: min(100%, var(--layout-field-max));
  padding: var(--spacing-24) var(--spacing-20) var(--spacing-20);
  corner-shape: superellipse(1.3);
}

.login__brand {
  @apply text-wordmark font-wordmark text-ink;
}

.login__title {
  @apply text-center text-dialog-title font-body text-ink;
}

.login__form {
  @apply flex flex-col gap-16;

  width: min(100%, var(--layout-form));
}

.login__password {
  @apply relative;
}

.login__toggle {
  @apply absolute right-4;

  top: 50%;
  transform: translateY(-50%);
}
</style>
