import { createRouter, createWebHistory } from "vue-router";
import { meQuery } from "@/entities/owner";
import { DataPage } from "@/pages/data";
import { ExerciseFormPage } from "@/pages/exercise-form";
import { ExerciseProgressPage } from "@/pages/exercise-progress";
import { ExercisesPage } from "@/pages/exercises";
import { HistoryPage } from "@/pages/history";
import { LogPage } from "@/pages/log";
import { LoginPage } from "@/pages/login";
import { NotFoundPage } from "@/pages/not-found";
import { SecurityPage } from "@/pages/security";
import { SettingsPage } from "@/pages/settings";
import { SetupPage } from "@/pages/setup";
import { TodayPage } from "@/pages/today";
import { WorkoutPage } from "@/pages/workout";
import { isNetworkError } from "@/shared/api";
import { basePath } from "@/shared/lib";
import { queryClient } from "../providers/query";

declare module "vue-router" {
  interface RouteMeta {
    // The focused layout: no navigation, at most 36 rem wide (05, "Responsive rules").
    focused?: boolean;
  }
}

export const router = createRouter({
  history: createWebHistory(basePath()),
  routes: [
    {
      path: "/login",
      name: "login",
      component: LoginPage,
      meta: { focused: true },
    },
    {
      path: "/setup",
      name: "setup",
      component: SetupPage,
      meta: { focused: true },
    },
    { path: "/", name: "today", component: TodayPage },
    {
      path: "/workouts/:id/log",
      name: "log",
      component: LogPage,
      meta: { focused: true },
    },
    { path: "/workouts/:id", name: "workout", component: WorkoutPage },
    { path: "/history", name: "history", component: HistoryPage },
    { path: "/exercises", name: "exercises", component: ExercisesPage },
    {
      path: "/exercises/new",
      name: "exercise-new",
      component: ExerciseFormPage,
    },
    {
      path: "/exercises/:id",
      name: "exercise",
      component: ExerciseProgressPage,
    },
    {
      path: "/exercises/:id/edit",
      name: "exercise-edit",
      component: ExerciseFormPage,
    },
    { path: "/settings", name: "settings", component: SettingsPage },
    { path: "/settings/security", name: "security", component: SecurityPage },
    { path: "/settings/data", name: "data", component: DataPage },
    {
      path: "/:pathMatch(.*)*",
      name: "not-found",
      component: NotFoundPage,
    },
  ],
});

// Every route but login needs a session, and until first-run setup is done every route but
// login and setup leads to setup. Offline without a kept Me, login says so (05, "Information architecture").
router.beforeEach(async (to) => {
  if (to.name === "login") return true;
  const me = await queryClient
    .fetchQuery(meQuery)
    .catch((e: unknown) => (isNetworkError(e) ? null : Promise.reject(e)));
  if (!me) return { name: "login", query: { next: to.fullPath } };
  const inSetup = me.must_change_password || !me.setup_completed;
  return inSetup && to.name !== "setup" ? { name: "setup" } : true;
});
