import { useMutation, useQueryClient } from "@tanstack/vue-query";
import { forgetMe } from "@/entities/owner";
import { apiRequest, AuthSessionListSchema, queryKeys } from "@/shared/api";

export const sessionsQuery = {
  queryKey: queryKeys.sessions,
  queryFn: () =>
    apiRequest("GET", "auth/sessions", { schema: AuthSessionListSchema }),
};

// Another device's session ends at once: its next request gets 401 (04-api.md, "Auth").
export function useRevokeSession() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => apiRequest("DELETE", `auth/sessions/${id}`),
    onSettled: () =>
      queryClient.invalidateQueries({ queryKey: queryKeys.sessions }),
  });
}

// "This device" logs out like a logout anywhere (R5-8); the guard then finds no Me.
export function useLogout() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: () => apiRequest("POST", "auth/logout"),
    onSuccess: () => {
      forgetMe();
      queryClient.setQueryData(queryKeys.me, null);
    },
  });
}
