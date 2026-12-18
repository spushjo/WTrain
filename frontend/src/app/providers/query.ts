import { QueryClient } from "@tanstack/vue-query";
import { queryDefaults } from "@/shared/api";

// One client for the app; the router guard reads Me through it too.
export const queryClient = new QueryClient({
  defaultOptions: { queries: queryDefaults },
});
