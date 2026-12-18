import { apiRequest, DashboardSchema, queryKeys } from "@/shared/api";

// as_of is the browser's clock, so the numbers follow the device's date (05, "Today").
export const dashboardQuery = {
  queryKey: queryKeys.dashboard,
  queryFn: () =>
    apiRequest(
      "GET",
      `analytics/dashboard?as_of=${encodeURIComponent(new Date().toISOString())}`,
      { schema: DashboardSchema },
    ),
};
