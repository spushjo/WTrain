<script setup lang="ts">
import { useQueryClient } from "@tanstack/vue-query";
import { watch } from "vue";
import { useOutbox } from "@/shared/api";
import { AppShell } from "@/widgets/app-shell";

const queryClient = useQueryClient();
const outbox = useOutbox();

// The banner goes when the server answers again, so what failed meanwhile must be fresh too.
watch(
  () => outbox.status.connection,
  (connection) => {
    if (connection !== "online") return;
    void queryClient.refetchQueries(
      { type: "active", predicate: (q) => q.state.status === "error" },
      { cancelRefetch: false },
    );
  },
);
</script>

<template>
  <AppShell />
</template>
