<script setup lang="ts">
import { computed, watch } from "vue";
import { useI18n } from "vue-i18n";
import { useRoute } from "vue-router";
import type { OutboxStatus } from "@/shared/api";
import { useAnnouncer } from "@/shared/lib";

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
      v-if="kind === 'offline'"
      class="connection-banner__icon"
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      stroke-width="1.8"
      stroke-linecap="round"
      stroke-linejoin="round"
      aria-hidden="true"
    >
      <path
        d="M2 8.5a15 15 0 0 1 5-3M22 8.5a15 15 0 0 0-11-4M5.5 12a10 10 0 0 1 3-1.8M18.5 12a10 10 0 0 0-5-2.4M9 15.5a5 5 0 0 1 6 0M12 19h0M3 3l18 18"
      />
    </svg>
    <RouterLink
      v-if="kind === 'signed_out'"
      class="connection-banner__link"
      :to="{ path: '/login', query: { next: route.fullPath } }"
      >{{ text }}</RouterLink
    >
    <span v-else>{{ text }}</span>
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
  @apply flex items-center gap-3 rounded-md border px-4 py-3 text-sm font-bold;
}

.connection-banner--offline,
.connection-banner--signed-out {
  @apply border-caution bg-surface text-ink;
}

.connection-banner--syncing {
  @apply border-line bg-surface text-muted;
}

.connection-banner--failed {
  @apply border-negative bg-surface text-ink;
}

.connection-banner__icon {
  @apply size-5 shrink-0 text-caution;
}

.connection-banner__link {
  @apply text-accent-strong underline;
}
</style>
