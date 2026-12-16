import { apiRequest, PrefillSchema, queryKeys } from "@/shared/api";

// as_of is the browser's clock, so the targets follow the device's date (05, "Today").
export function prefillQuery(exerciseId: string) {
  return {
    queryKey: queryKeys.prefill(exerciseId),
    queryFn: () =>
      apiRequest(
        "GET",
        `exercises/${exerciseId}/prefill?as_of=${encodeURIComponent(new Date().toISOString())}`,
        { schema: PrefillSchema },
      ),
  };
}
