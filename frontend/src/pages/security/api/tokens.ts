import { useMutation, useQueryClient } from "@tanstack/vue-query";
import {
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
    onSettled: () =>
      queryClient.invalidateQueries({ queryKey: queryKeys.tokens }),
  });
}
