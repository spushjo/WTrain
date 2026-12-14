import { useMutation, useQueryClient } from "@tanstack/vue-query";
import {
  apiRequest,
  type ProfilePatch,
  ProfileSchema,
  queryKeys,
} from "@/shared/api";

export const profileQuery = {
  queryKey: queryKeys.profile,
  queryFn: () => apiRequest("GET", "profile", { schema: ProfileSchema }),
};

// Me carries the profile and setup_completed, so a patch makes the next guard reload it.
export function useProfileMutation() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (patch: ProfilePatch) =>
      apiRequest("PATCH", "profile", { schema: ProfileSchema, body: patch }),
    onSuccess: async (profile) => {
      queryClient.setQueryData(queryKeys.profile, profile);
      await queryClient.invalidateQueries({ queryKey: queryKeys.me });
    },
  });
}
