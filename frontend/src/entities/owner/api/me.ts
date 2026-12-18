import {
  ApiError,
  apiRequest,
  isNetworkError,
  type Me,
  MeSchema,
  queryKeys,
  setCsrfToken,
} from "@/shared/api";

const storageKey = "wtrain.me";

// The signed-in owner, or null without a session; loaded once per page load. Offline it is the
// last Me kept in localStorage, so a reload mid-workout opens (05, "Information architecture").
export const meQuery = {
  queryKey: queryKeys.me,
  queryFn: async (): Promise<Me | null> => {
    try {
      const me = await apiRequest("GET", "auth/me", { schema: MeSchema });
      localStorage.setItem(storageKey, JSON.stringify(me));
      return rememberMe(me);
    } catch (error) {
      if (error instanceof ApiError && error.status === 401) {
        forgetMe();
        return null;
      }
      const stored = isNetworkError(error) ? storedMe() : null;
      if (stored) return rememberMe(stored);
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

// Logout and a 401 end the session, so an offline start must not find it.
export function forgetMe(): void {
  setCsrfToken(null);
  localStorage.removeItem(storageKey);
}

function storedMe(): Me | null {
  const parsed = MeSchema.safeParse(
    JSON.parse(localStorage.getItem(storageKey) ?? "null"),
  );
  return parsed.success ? parsed.data : null;
}
