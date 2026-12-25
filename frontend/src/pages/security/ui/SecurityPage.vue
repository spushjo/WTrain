<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { computed, nextTick, ref, useTemplateRef } from "vue";
import { useI18n } from "vue-i18n";
import { useRouter } from "vue-router";
import { profileQuery } from "@/entities/owner";
import { CreateTokenRequestSchema, messageKeyOf } from "@/shared/api";
import { formatShortDate, formatTime, useForm } from "@/shared/lib";
import {
  AppButton,
  AppForm,
  AppPanel,
  AppSkeleton,
  CheckboxGroup,
  EmptyState,
  ErrorState,
  FormField,
  FormMessage,
  PageHeader,
  RowList,
  type RowListItem,
  TextInput,
} from "@/shared/ui";
import { sessionsQuery, useLogout, useRevokeSession } from "../api/sessions";
import { tokensQuery, useCreateToken, useRevokeToken } from "../api/tokens";
import { clientOf } from "../model/browserName";

interface Row extends RowListItem {
  // Absent when a token can no longer be revoked.
  action?: string;
}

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

// An unknown client keeps its own words, which name it better than nothing.
function browserName(userAgent: string): string {
  const known = clientOf(userAgent);
  if (!known) return userAgent || t("security.unknown_browser");
  const { browser, system } = known;
  return browser
    ? t("security.browser", { browser, system })
    : t("security.app", { system });
}

// This device first (05, "Settings, Security, Data"); the rest as the server orders them.
const sessionItems = computed<Row[]>(() =>
  [...(sessions.data.value?.items ?? [])]
    .sort((a, b) => Number(b.current) - Number(a.current))
    .map((s) => ({
      id: s.id,
      name: browserName(s.user_agent),
      details: [t("security.last_seen", when(s.last_seen_at))],
      detailBadge: s.current ? t("security.this_device") : undefined,
      action: t("security.log_out"),
    })),
);

const tokenItems = computed<Row[]>(() =>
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
      name: token.name,
      details: [
        t("security.token_prefix", { prefix: token.token_prefix }),
        t("security.scopes_list", { scopes: token.scopes.join(", ") }),
        token.last_used_at
          ? t("security.last_used", when(token.last_used_at))
          : t("security.never_used"),
      ],
      badge: status,
      action: status ? undefined : t("security.revoke"),
    };
  }),
);

// The row whose action runs: it alone shows the spinner, and the others wait.
const acting = ref<string | null>(null);

async function act(run: () => Promise<unknown>, id: string | null = null) {
  failure.value = null;
  acting.value = id;
  try {
    await run();
  } catch (e) {
    failure.value = t(messageKeyOf(e));
  } finally {
    acting.value = null;
  }
}

function endSession(id: string) {
  const session = sessions.data.value?.items.find((s) => s.id === id);
  if (!session?.current) return act(() => revokeSession.mutateAsync(id), id);
  return act(async () => {
    await logout.mutateAsync();
    await router.push({ name: "login" });
  }, id);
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
const plaintextField = useTemplateRef("plaintext");

async function create() {
  plaintext.value = null;
  copied.value = false;
  await act(() =>
    submit(async (body) => {
      const created = await createToken.mutateAsync(body);
      Object.assign(values, { ...empty, scopes: [] });
      plaintext.value = created.token;
      await nextTick();
      plaintextField.value?.focus();
    }),
  );
}

// Without the Clipboard API (plain http) the text is selected for a manual copy.
async function copy() {
  try {
    await navigator.clipboard.writeText(plaintext.value ?? "");
    copied.value = true;
  } catch {
    plaintextField.value?.select();
  }
}
</script>

<template>
  <div class="security-page">
    <PageHeader :title="t('security.title')" />
    <FormMessage v-if="failure" class="security-page__message">{{ failure }}</FormMessage>
    <AppPanel :joined="!failure" :title="t('security.sessions_title')">
      <AppSkeleton v-if="sessions.isPending.value" />
      <ErrorState
        v-else-if="sessions.isLoadingError.value"
        :error="sessions.error.value"
        :busy="sessions.isFetching.value"
        @retry="sessions.refetch()"
      />
      <EmptyState
        v-else-if="!sessionItems.length"
        :message="t('security.no_sessions')"
      />
      <RowList
        v-else
        :label="t('security.sessions_title')"
        :items="sessionItems"
      >
        <template #action="{ item, describedBy }">
          <AppButton
            small
            :busy="acting === item.id"
            :disabled="acting !== null"
            :aria-describedby="describedBy"
            @click="endSession(item.id)"
          >
            {{ item.action }}
          </AppButton>
        </template>
      </RowList>
    </AppPanel>
    <AppPanel :title="t('security.tokens_title')">
      <div class="security-page__tokens">
        <AppForm novalidate @submit.prevent="create">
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
          <template #actions>
            <AppButton type="submit" variant="primary" large :busy="busy">
              {{ t("security.create_token") }}
            </AppButton>
          </template>
        </AppForm>
        <FormField
          v-if="plaintext"
          v-slot="{ id, describedBy }"
          :label="t('security.new_token')"
          :hint="t('security.copy_warning')"
        >
          <TextInput
            :id="id"
            ref="plaintext"
            :model-value="plaintext"
            readonly
            :aria-describedby="describedBy"
            :action="copied ? t('security.copied') : t('security.copy')"
            @action="copy"
          />
        </FormField>
        <AppSkeleton v-if="tokens.isPending.value" />
        <ErrorState
          v-else-if="tokens.isLoadingError.value"
          :error="tokens.error.value"
          :busy="tokens.isFetching.value"
          @retry="tokens.refetch()"
        />
        <EmptyState
          v-else-if="!tokenItems.length"
          :message="t('security.no_tokens')"
        />
        <RowList v-else :label="t('security.tokens_title')" :items="tokenItems">
          <template #action="{ item, describedBy }">
            <AppButton
              v-if="item.action"
              small
              :busy="acting === item.id"
              :disabled="acting !== null"
              :aria-describedby="describedBy"
              @click="act(() => revokeToken.mutateAsync(item.id), item.id)"
            >
              {{ item.action }}
            </AppButton>
          </template>
        </RowList>
      </div>
    </AppPanel>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.security-page {
  @apply flex flex-col gap-2;
}

.security-page__tokens {
  @apply flex flex-col gap-5;
}

.security-page__message {
  @apply mx-4 sm:mx-0;
}
</style>
