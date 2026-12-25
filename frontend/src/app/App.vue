<script setup lang="ts">
import { useQueryClient } from "@tanstack/vue-query";
import { watch } from "vue";
import { useOutbox } from "@/shared/api";
import { AppShell } from "@/widgets/app-shell";

const queryClient = useQueryClient();
const outbox = useOutbox();

// The banner goes when the server answers again, so what failed or came from the cache is read anew.
watch(
  () => outbox.status.connection,
  (connection) => {
    if (connection !== "online") return;
    void queryClient.refetchQueries({ type: "active" }, { cancelRefetch: false });
  },
);
</script>

<template>
  <AppShell />
</template>
