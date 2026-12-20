<script setup lang="ts">
import { useQueryClient } from "@tanstack/vue-query";
import { nextTick, ref, useTemplateRef } from "vue";
import { useI18n } from "vue-i18n";
import { useRouter } from "vue-router";
import { useProfileMutation } from "@/entities/owner";
import { ChangePasswordForm } from "@/features/change-password";
import { ProfileFields } from "@/features/edit-profile";
import { type Me, messageKeyOf, queryKeys } from "@/shared/api";
import { AppButton, FormMessage } from "@/shared/ui";

const { t } = useI18n();
const router = useRouter();
const queryClient = useQueryClient();
// The router guard loaded Me before this page opened.
const me = queryClient.getQueryData<Me | null>(queryKeys.me);

const step = ref<1 | 2>(me?.must_change_password ? 1 : 2);
const timeZone = ref(Intl.DateTimeFormat().resolvedOptions().timeZone);
const unitSystem = ref(me?.user.unit_system ?? "metric");
const profile = useProfileMutation();
const failure = ref<string | null>(null);
const root = useTemplateRef("root");
const message = useTemplateRef("message");

// The password form goes away with step 1, so focus moves to the new step's title.
async function passwordChanged() {
  step.value = 2;
  await queryClient.invalidateQueries({ queryKey: queryKeys.me });
  await nextTick();
  const title = root.value?.querySelector("h1");
  title?.setAttribute("tabindex", "-1");
  title?.focus();
}

async function finish() {
  failure.value = null;
  try {
    await profile.mutateAsync({
      time_zone: timeZone.value,
      unit_system: unitSystem.value,
      setup_completed: true,
    });
  } catch (e) {
    failure.value = t(messageKeyOf(e));
    await nextTick();
    message.value?.focus();
    return;
  }
  await router.replace({ name: "today" });
}
</script>

<template>
  <div ref="root" class="setup">
    <div class="setup__panel">
      <span class="setup__brand">{{ t("app.name") }}</span>
      <p class="setup__meta">{{ t("setup.step", { step }) }}</p>
      <h1 class="setup__title">
        {{ step === 1 ? t("setup.password_title") : t("setup.profile_title") }}
      </h1>
      <ChangePasswordForm
        v-if="step === 1"
        class="setup__password"
        :submit-label="t('setup.continue')"
        @changed="passwordChanged"
      />
      <form v-else class="setup__form" @submit.prevent="finish">
        <FormMessage v-if="failure" ref="message">{{ failure }}</FormMessage>
        <ProfileFields
          v-model:time-zone="timeZone"
          v-model:unit-system="unitSystem"
        />
        <AppButton
          type="submit"
          variant="primary"
          large
          block
          :busy="profile.isPending.value"
        >
          {{ t("setup.finish") }}
        </AppButton>
      </form>
    </div>
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

/* The login card (05, "Setup"): the same wordmark, step line, title and 300 px form. */
.setup {
  @apply grid justify-items-center bg-bg;

  min-height: 100%;
  padding: var(--layout-overlay-top) var(--spacing-16) var(--spacing-16);
}

.setup__panel {
  @apply flex flex-col items-center gap-16 rounded-island bg-surface;

  width: min(100%, var(--layout-field-max));
  padding: var(--spacing-24) var(--spacing-20) var(--spacing-20);
  corner-shape: superellipse(1.3);
}

.setup__brand {
  @apply text-wordmark font-wordmark text-ink;
}

.setup__meta {
  @apply text-meta font-body text-muted;
}

.setup__title {
  @apply text-center text-dialog-title font-body text-ink;
}

.setup__password {
  width: min(100%, var(--layout-form));
}

.setup__form {
  @apply flex flex-col gap-16;

  width: min(100%, var(--layout-form));
}
</style>
