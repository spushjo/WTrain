import { QueryClient } from "@tanstack/vue-query";

// One client for the app; the router guard reads Me through it too.
export const queryClient = new QueryClient();
