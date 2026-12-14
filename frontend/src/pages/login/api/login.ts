import { apiRequest, type LoginRequest, MeSchema } from "@/shared/api";

export function logIn(credentials: LoginRequest) {
  return apiRequest("POST", "auth/login", {
    schema: MeSchema,
    body: credentials,
  });
}
