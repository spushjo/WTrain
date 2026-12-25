import { QueryCache, QueryClient } from "@tanstack/vue-query";
import {
  ApiError,
  isNetworkError,
  queryDefaults,
  useOutbox,
} from "@/shared/api";

// One client for the app; the router guard reads Me through it too.
export const queryClient = new QueryClient({
  defaultOptions: { queries: queryDefaults },
  // A failed refresh leaves the loaded data on screen, so the connection banner says why (05, "Offline").
  queryCache: new QueryCache({
    onError: (error, query) => {
      const status = error instanceof ApiError ? error.status : null;
      if (isNetworkError(error) || status === 401) useOutbox().check();
      // What the server no longer has must not stay on screen.
      if (status === 404) query.setState({ data: undefined });
    },
  }),
});
