<script setup lang="ts">
import { computed, watch } from "vue";
import { useI18n } from "vue-i18n";
import { useRoute } from "vue-router";
import type { OutboxStatus } from "@/shared/api";
import { icons, useAnnouncer } from "@/shared/lib";

const props = defineProps<{ status: OutboxStatus }>();
const { t } = useI18n();
const route = useRoute();
const { announce } = useAnnouncer();

// One message at a time: being offline matters most while logging, a refused write last (05).
const kind = computed(() => {
  const { connection, failed } = props.status;
  if (connection !== "online") return connection;
  return failed.length > 0 ? "failed" : null;
});
// Each state has its own icon, so none is told by colour alone (05, "Accessibility").
const icon = computed(() => {
  switch (kind.value) {
    case "offline":
      return icons.offline;
    case "syncing":
      return icons.sync;
    case "signed_out":
      return icons["sign-in"];
    default:
      return icons.alert;
  }
});
const waiting = computed(() => props.status.pending.length);
const text = computed(() => {
  switch (kind.value) {
    case "offline":
      return t("sync.offline", waiting.value);
    case "syncing":
      return t("sync.syncing", waiting.value);
    case "signed_out":
      return t("sync.reauth", waiting.value);
    case "failed":
      return t("sync.failed", props.status.failed.length);
    default:
      return "";
  }
});

// Read out when the state changes, not on every set queued (05, "Accessibility").
watch(kind, (now) => {
  if (now) void announce(text.value);
});
</script>

<template>
  <div
    v-if="kind"
    class="connection-banner"
    :class="{
      'connection-banner--offline': kind === 'offline',
      'connection-banner--syncing': kind === 'syncing',
      'connection-banner--signed-out': kind === 'signed_out',
      'connection-banner--failed': kind === 'failed',
    }"
  >
    <svg
      class="connection-banner__icon"
      viewBox="0 0 24 24"
      width="20"
      height="20"
      fill="none"
      stroke="currentColor"
      stroke-width="2.3"
      stroke-linecap="round"
      stroke-linejoin="round"
      aria-hidden="true"
    >
      <path v-for="d in icon" :key="d" :d="d" />
    </svg>
    <span class="connection-banner__text">
      <RouterLink
        v-if="kind === 'signed_out'"
        class="connection-banner__link"
        :to="{ path: '/login', query: { next: route.fullPath } }"
      >{{ text }}</RouterLink
      >
      <template v-else>{{ text }}</template>
    </span>
    <RouterLink
      v-if="kind === 'failed'"
      class="connection-banner__link"
      :to="status.failed[0]!.origin"
    >{{ t("sync.review") }}</RouterLink
    >
  </div>
</template>

<style scoped>
@reference "@/shared/ui/tailwind.css";

.connection-banner {
  @apply flex items-center gap-8 bg-caution-wash px-16 py-10 text-body-small font-body text-ink;

  min-height: var(--size-banner);
}

.connection-banner__icon {
  @apply shrink-0;
}

.connection-banner--offline .connection-banner__icon,
.connection-banner--signed-out .connection-banner__icon {
  @apply text-caution;
}

.connection-banner--syncing .connection-banner__icon {
  @apply text-muted;
}

.connection-banner--failed .connection-banner__icon {
  @apply text-negative;
}

.connection-banner__text {
  @apply mr-auto;

  min-width: 0;
}

.connection-banner__link {
  @apply relative flex-none text-label font-body text-ink underline;
}

.connection-banner__link:hover {
  opacity: var(--opacity-hover);
}

/* A 48 px hit area around a link that reads smaller (05, "Accessibility"). */
.connection-banner__link::after {
  @apply absolute;

  content: "";
  left: 50%;
  top: 50%;
  width: max(100%, var(--size-target-workout));
  height: var(--size-target-workout);
  transform: translate(-50%, -50%);
}
</style>
