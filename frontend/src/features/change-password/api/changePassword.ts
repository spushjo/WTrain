import { apiRequest, type ChangePasswordRequest } from "@/shared/api";

// The server ends every other session of the owner (04-api.md, "Auth").
export function changePassword(body: ChangePasswordRequest): Promise<void> {
  return apiRequest("PUT", "auth/password", { body });
}
