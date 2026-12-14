import {
  ApiError,
  apiRequest,
  type Me,
  MeSchema,
  queryKeys,
  setCsrfToken,
} from "@/shared/api";

// The signed-in owner, or null without a session; loaded once per page load (05, "Information architecture").
export const meQuery = {
  queryKey: queryKeys.me,
  queryFn: async (): Promise<Me | null> => {
    try {
      return rememberMe(
        await apiRequest("GET", "auth/me", { schema: MeSchema }),
      );
    } catch (error) {
      if (error instanceof ApiError && error.status === 401) return null;
      throw error;
    }
  },
  staleTime: Infinity,
  retry: false,
};

// Every write of this session needs Me's CSRF token.
export function rememberMe(me: Me): Me {
  setCsrfToken(me.csrf_token);
  return me;
}
