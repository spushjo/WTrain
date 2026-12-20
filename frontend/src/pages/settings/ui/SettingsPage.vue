<script setup lang="ts">
import { useQuery } from "@tanstack/vue-query";
import { ref, watch } from "vue";
import { useI18n } from "vue-i18n";
import { profileQuery, useProfileMutation } from "@/entities/owner";
import { ChangePasswordForm } from "@/features/change-password";
import { AppearancePicker, ProfileFields } from "@/features/edit-profile";
import {
  applyAccent,
  applyTheme,
  isAccent,
  isTheme,
} from "@/features/switch-theme";
import { messageKeyOf, type ProfilePatch } from "@/shared/api";
import {
  AppPanel,
  AppSkeleton,
  ErrorState,
  FormField,
  FormMessage,
  PageHeader,
  SelectInput,
} from "@/shared/ui";

const { t } = useI18n();
const profile = useQuery(profileQuery);
const patch = useProfileMutation();
const timeZone = ref("");
const unitSystem = ref("");
const theme = ref("");
const accent = ref("");
const locale = ref("");
const status = ref<{ text: string; error: boolean } | null>(null);
const passwordChanged = ref(false);

function showStored() {
  const p = profile.data.value;
  if (!p) return;
  timeZone.value = p.time_zone;
  unitSystem.value = p.unit_system;
  theme.value = p.theme;
  accent.value = p.accent;
  locale.value = p.locale;
}
watch(profile.data, showStored, { immediate: true });

// Each choice is saved as it is made, like the theme (05, "Settings, Security, Data").
async function save(change: ProfilePatch) {
  status.value = null;
  try {
    await patch.mutateAsync(change);
    status.value = { text: t("settings.saved"), error: false };
  } catch (e) {
    status.value = { text: t(messageKeyOf(e)), error: true };
    showStored();
    const stored = profile.data.value;
    if (change.theme && isTheme(stored?.theme)) applyTheme(stored.theme);
    if (change.accent && isAccent(stored?.accent)) applyAccent(stored.accent);
  }
}

function changeTimeZone(zone: string) {
  if (zone !== profile.data.value?.time_zone) void save({ time_zone: zone });
}

function changeUnits(units: string) {
  if (units !== profile.data.value?.unit_system)
    void save({ unit_system: units });
}

// The page switches before the server answers (05, "Themes").
function changeTheme(choice: string) {
  if (!isTheme(choice) || choice === profile.data.value?.theme) return;
  applyTheme(choice);
  void save({ theme: choice });
}

function changeAccent(choice: string) {
  if (!isAccent(choice) || choice === profile.data.value?.accent) return;
  applyAccent(choice);
  void save({ accent: choice });
}
</script>

<template>
  <div class="settings-page">
    <PageHeader :title="t('settings.title')">
      <template #actions>
        <div class="settings-page__links">
          <RouterLink class="settings-page__link" :to="{ name: 'security' }">
            {{ t("settings.security_link") }}
          </RouterLink>
          <RouterLink class="settings-page__link" :to="{ name: 'data' }">
            {{ t("settings.data_link") }}
          </RouterLink>
        </div>
      </template>
    </PageHeader>
    <AppPanel :title="t('settings.profile_title')">
      <AppSkeleton v-if="profile.isPending.value" />
      <ErrorState
        v-else-if="profile.isError.value"
        :error="profile.error.value"
        :busy="profile.isFetching.value"
        @retry="profile.refetch()"
      />
      <div v-else class="settings-page__section">
        <ProfileFields
          v-model:time-zone="timeZone"
          v-model:unit-system="unitSystem"
          @update:time-zone="changeTimeZone"
          @update:unit-system="changeUnits"
        />
        <FormField v-slot="{ id }" :label="t('settings.language')">
          <SelectInput
            :id="id"
            v-model="locale"
            :options="[{ value: 'en-US', label: t('settings.language_en_us') }]"
          />
        </FormField>
        <FormMessage
          v-if="status"
          :variant="status.error ? 'error' : 'success'"
        >
          {{ status.text }}
        </FormMessage>
      </div>
    </AppPanel>
    <AppPanel v-if="profile.data.value">
      <div class="settings-page__section">
        <AppearancePicker
          v-model:theme="theme"
          v-model:accent="accent"
          @update:theme="changeTheme"
          @update:accent="changeAccent"
        />
      </div>
    </AppPanel>
    <AppPanel :title="t('settings.change_password')">
      <div class="settings-page__section">
        <FormMessage v-if="passwordChanged" variant="success">
          {{ t("settings.password_changed") }}
        </FormMessage>
        <ChangePasswordForm
          :submit-label="t('settings.change_password')"
          @changed="passwordChanged = true"
        />
      </div>
    </AppPanel>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.settings-page {
  @apply flex flex-col gap-16;
}

.settings-page__links {
  @apply flex flex-col items-end gap-2;
}

.settings-page__link {
  @apply flex items-center text-label font-body text-accent;

  min-height: var(--size-target-min);
}

.settings-page__section {
  @apply flex flex-col gap-16;
}
</style>
