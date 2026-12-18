<script setup lang="ts">
import { useMutation, useQueryClient } from "@tanstack/vue-query";
import { computed, nextTick, ref, useTemplateRef } from "vue";
import { useI18n } from "vue-i18n";
import { useRoute, useRouter } from "vue-router";
import { rememberMe } from "@/entities/owner";
import { ApiError, queryKeys } from "@/shared/api";
import {
  AppButton,
  AppPanel,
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
    <AppPanel class="login__panel">
      <p class="login__brand">{{ t("app.name") }}</p>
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
              :disabled="busy"
            />
            <AppButton variant="ghost" @click="passwordShown = !passwordShown">
              {{
                passwordShown
                  ? t("login.hide_password")
                  : t("login.show_password")
              }}
            </AppButton>
          </div>
        </FormField>
        <AppButton type="submit" variant="primary" block :busy="busy">
          {{ t("login.submit") }}
        </AppButton>
      </form>
    </AppPanel>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.login {
  @apply flex flex-1 items-center justify-center;
}

.login__panel {
  @apply w-full max-w-96;
}

.login__brand {
  @apply font-display text-2xl font-semibold text-accent;
}

.login__title {
  @apply text-3xl text-ink;
}

.login__form {
  @apply flex flex-col gap-4;
}

.login__password {
  @apply flex gap-2;
}
</style>
