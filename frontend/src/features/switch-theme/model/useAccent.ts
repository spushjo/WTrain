import { useQuery } from "@tanstack/vue-query";
import { watch } from "vue";
import { meQuery } from "@/entities/owner";
import { applyAccent, isAccent, storedAccent } from "./accent";

// Keeps localStorage and the attribute in step with the profile, which another device may change.
export function useAccent(): void {
  applyAccent(storedAccent());
  const me = useQuery({ ...meQuery, enabled: false });
  watch(
    () => me.data.value?.user.accent,
    (accent) => {
      if (isAccent(accent)) applyAccent(accent);
    },
    { immediate: true },
  );
}
