<script setup lang="ts">
import { computed, watch } from "vue";
import { useI18n } from "vue-i18n";
import { useRoute } from "vue-router";
import type { OutboxStatus } from "@/shared/api";
import { useAnnouncer } from "@/shared/lib";
import { AppIcon } from "@/shared/ui";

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
    <AppIcon
      v-if="kind !== 'syncing'"
      class="connection-banner__icon"
      name="circle-attention"
    />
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
  @apply mx-4 flex items-start gap-2.5 rounded-alert bg-popover p-2.5 text-sm text-ink shadow-floating max-sm:mt-2 sm:mx-0;
}

.connection-banner__icon {
  @apply text-muted;
}

.connection-banner--offline .connection-banner__icon,
.connection-banner--signed-out .connection-banner__icon,
.connection-banner--failed .connection-banner__icon {
  @apply text-negative;
}

.connection-banner--syncing {
  @apply text-muted;
}

.connection-banner__link {
  @apply relative ml-auto shrink-0 text-accent no-underline after:absolute after:-inset-3.25;
}

/* The whole sentence is the link, so it wraps like the other messages. */
.connection-banner--signed-out .connection-banner__link {
  @apply ml-0 shrink;
}
</style>
