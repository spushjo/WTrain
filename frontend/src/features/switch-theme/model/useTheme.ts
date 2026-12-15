import { useQuery } from "@tanstack/vue-query";
import { watch } from "vue";
import { meQuery } from "@/entities/owner";
import { applyTheme, isTheme, storedTheme } from "./theme";

// Keeps localStorage and the attribute in step with the profile, which another device may change.
export function useTheme(): void {
  applyTheme(storedTheme());
  const me = useQuery({ ...meQuery, enabled: false });
  watch(
    () => me.data.value?.user.theme,
    (theme) => {
      if (isTheme(theme)) applyTheme(theme);
    },
    { immediate: true },
  );
}
