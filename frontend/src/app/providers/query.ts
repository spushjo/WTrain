import { QueryCache, QueryClient } from "@tanstack/vue-query";
import {
  ApiError,
  isNetworkError,
  onCachedAnswer,
  queryDefaults,
  useOutbox,
} from "@/shared/api";

onCachedAnswer(() => useOutbox().lost("offline"));

// One client for the app; the router guard reads Me through it too.
export const queryClient = new QueryClient({
  defaultOptions: { queries: queryDefaults },
  // A failed refresh leaves the loaded data on screen, so the connection banner says why (05, "Offline").
  queryCache: new QueryCache({
    onError: (error, query) => {
      if (isNetworkError(error)) useOutbox().lost("offline");
      if (!(error instanceof ApiError)) return;
      if (error.status === 401) useOutbox().lost("signed_out");
      // What the server no longer has must not stay on screen; a proxy's own 404 says nothing.
      if (error.code === "not_found") query.setState({ data: undefined });
    },
  }),
});
