import { useMutation, useQueryClient } from "@tanstack/vue-query";
import {
  type ApiTokenList,
  ApiTokenListSchema,
  apiRequest,
  type CreateTokenRequest,
  CreatedTokenSchema,
  queryKeys,
} from "@/shared/api";

export const tokensQuery = {
  queryKey: queryKeys.tokens,
  queryFn: () => apiRequest("GET", "tokens", { schema: ApiTokenListSchema }),
};

export function useCreateToken() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (body: CreateTokenRequest) =>
      apiRequest("POST", "tokens", { schema: CreatedTokenSchema, body }),
    onSuccess: () =>
      queryClient.invalidateQueries({ queryKey: queryKeys.tokens }),
  });
}

export function useRevokeToken() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (id: string) => apiRequest("DELETE", `tokens/${id}`),
    // Shown even if the refetch gets no answer.
    onSuccess: (_, id) =>
      queryClient.setQueryData<ApiTokenList>(
        queryKeys.tokens,
        (list) =>
          list && {
            items: list.items.map((token) =>
              token.id === id
                ? { ...token, revoked_at: new Date().toISOString() }
                : token,
            ),
          },
      ),
    onSettled: () =>
      queryClient.invalidateQueries({ queryKey: queryKeys.tokens }),
  });
}
