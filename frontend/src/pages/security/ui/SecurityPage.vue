<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { computed, nextTick, ref, useId, useTemplateRef } from "vue";
import { useI18n } from "vue-i18n";
import { useRouter } from "vue-router";
import { profileQuery } from "@/entities/owner";
import { ApiError, messageKeyOf, CreateTokenRequestSchema } from "@/shared/api";
import { formatShortDate, formatTime, useForm } from "@/shared/lib";
import {
  AppButton,
  AppPanel,
  AppSkeleton,
  CheckboxGroup,
  ErrorState,
  FormField,
  FormMessage,
  PageHeader,
  TextInput,
} from "@/shared/ui";
import { sessionsQuery, useLogout, useRevokeSession } from "../api/sessions";
import { tokensQuery, useCreateToken, useRevokeToken } from "../api/tokens";
import TokenList, { type TokenListItem } from "./TokenList.vue";

const { t } = useI18n();
const router = useRouter();
const profile = useQuery(profileQuery);
const sessions = useQuery(sessionsQuery);
const tokens = useQuery(tokensQuery);
const revokeSession = useRevokeSession();
const logout = useLogout();
const createToken = useCreateToken();
const revokeToken = useRevokeToken();
const failure = ref<string | null>(null);

function when(at: string) {
  const zone = profile.data.value?.time_zone ?? "UTC";
  return { date: formatShortDate(at, zone), time: formatTime(at, zone) };
}

// This device first (05, "Settings, Security, Data"); the rest as the server orders them.
const sessionItems = computed<TokenListItem[]>(() =>
  [...(sessions.data.value?.items ?? [])]
    .sort((a, b) => Number(b.current) - Number(a.current))
    .map((s) => ({
      id: s.id,
      title: s.user_agent || t("security.unknown_browser"),
      details: [t("security.last_seen", when(s.last_seen_at))],
      status: s.current ? t("security.this_device") : undefined,
      action: t("security.log_out"),
      busy: revokeSession.isPending.value || logout.isPending.value,
    })),
);

const tokenItems = computed<TokenListItem[]>(() =>
  (tokens.data.value?.items ?? []).map((token) => {
    const expired =
      token.expires_at !== null && Date.parse(token.expires_at) <= Date.now();
    const status = token.revoked_at
      ? t("security.revoked")
      : expired
        ? t("security.expired")
        : undefined;
    return {
      id: token.id,
      title: token.name,
      details: [
        t("security.token_prefix", { prefix: token.token_prefix }),
        t("security.scopes_list", { scopes: token.scopes.join(", ") }),
        token.last_used_at
          ? t("security.last_used", when(token.last_used_at))
          : t("security.never_used"),
      ],
      status,
      action: status ? undefined : t("security.revoke"),
      busy: revokeToken.isPending.value,
    };
  }),
);

async function act(run: () => Promise<unknown>) {
  failure.value = null;
  try {
    await run();
  } catch (e) {
    failure.value = t(
      e instanceof ApiError ? e.messageKey : "api.error.internal",
    );
  }
}

function endSession(id: string) {
  const session = sessions.data.value?.items.find((s) => s.id === id);
  if (!session?.current) return act(() => revokeSession.mutateAsync(id));
  return act(async () => {
    await logout.mutateAsync();
    await router.push({ name: "login" });
  });
}

const scopeOptions = computed(() => [
  { value: "read", label: t("security.scope_read") },
  { value: "write", label: t("security.scope_write") },
  { value: "admin", label: t("security.scope_admin") },
]);
// The generated schema has no array minimum; the server's rule is the same (scopes required).
const schema = CreateTokenRequestSchema.refine((v) => v.scopes.length > 0, {
  path: ["scopes"],
  message: t("api.field.required"),
});
const empty = { name: "", scopes: [] as string[], expires_at: null };
const { values, errors, busy, submit } = useForm(schema, empty);
const plaintext = ref<string | null>(null);
const copied = ref(false);
const warningId = useId();
const plaintextField = useTemplateRef<{ $el: HTMLInputElement }>("plaintext");

async function create() {
  plaintext.value = null;
  copied.value = false;
  await act(() =>
    submit(async (body) => {
      const created = await createToken.mutateAsync(body);
      Object.assign(values, { ...empty, scopes: [] });
      plaintext.value = created.token;
      await nextTick();
      plaintextField.value?.$el.focus();
    }),
  );
}

// Without the Clipboard API (plain http) the text is selected for a manual copy.
async function copy() {
  try {
    await navigator.clipboard.writeText(plaintext.value ?? "");
    copied.value = true;
  } catch {
    plaintextField.value?.$el.select();
  }
}
</script>

<template>
  <div class="security-page">
    <PageHeader :title="t('security.title')" />
    <FormMessage v-if="failure">{{ failure }}</FormMessage>
    <AppPanel :title="t('security.sessions_title')">
      <AppSkeleton v-if="sessions.isPending.value" />
      <ErrorState
        v-else-if="sessions.isError.value"
        :message="t(messageKeyOf(sessions.error.value))"
        :busy="sessions.isFetching.value"
        @retry="sessions.refetch()"
      />
      <TokenList
        v-else
        :label="t('security.sessions_title')"
        :items="sessionItems"
        :empty="t('security.no_sessions')"
        @action="endSession"
      />
    </AppPanel>
    <AppPanel :title="t('security.tokens_title')">
      <form class="security-page__form" novalidate @submit.prevent="create">
        <FormField
          v-slot="{ id, describedBy, invalid }"
          :label="t('security.token_name')"
          :error="errors.name"
        >
          <TextInput
            :id="id"
            v-model="values.name"
            required
            :aria-describedby="describedBy"
            :invalid="invalid"
            :disabled="busy"
          />
        </FormField>
        <CheckboxGroup
          v-model="values.scopes"
          :legend="t('security.token_scopes')"
          :options="scopeOptions"
          :error="errors.scopes"
          :disabled="busy"
        />
        <AppButton
          class="security-page__submit"
          type="submit"
          variant="primary"
          :busy="busy"
        >
          {{ t("security.create_token") }}
        </AppButton>
      </form>
      <div v-if="plaintext" class="security-page__created">
        <FormField v-slot="{ id }" :label="t('security.new_token')">
          <div class="security-page__plaintext">
            <TextInput
              :id="id"
              ref="plaintext"
              :model-value="plaintext"
              readonly
              :aria-describedby="warningId"
            />
            <AppButton @click="copy">
              {{ copied ? t("security.copied") : t("security.copy") }}
            </AppButton>
          </div>
        </FormField>
        <p :id="warningId" class="security-page__warning">
          {{ t("security.copy_warning") }}
        </p>
      </div>
      <AppSkeleton v-if="tokens.isPending.value" />
      <ErrorState
        v-else-if="tokens.isError.value"
        :message="t(messageKeyOf(tokens.error.value))"
        :busy="tokens.isFetching.value"
        @retry="tokens.refetch()"
      />
      <TokenList
        v-else
        :label="t('security.tokens_title')"
        :items="tokenItems"
        :empty="t('security.no_tokens')"
        @action="(id) => act(() => revokeToken.mutateAsync(id))"
      />
    </AppPanel>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.security-page {
  @apply flex flex-col gap-6;
}

.security-page__form {
  @apply flex flex-col gap-4;
}

.security-page__submit {
  @apply self-start;
}

.security-page__created {
  @apply flex flex-col gap-2 rounded-md border border-caution p-4;
}

.security-page__plaintext {
  @apply flex gap-2;
}

.security-page__warning {
  @apply text-sm font-bold text-caution;
}
</style>
