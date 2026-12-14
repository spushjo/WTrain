import { createRouter, createWebHistory } from "vue-router";
import { meQuery } from "@/entities/owner";
import { LoginPage } from "@/pages/login";
import { SecurityPage } from "@/pages/security";
import { SettingsPage } from "@/pages/settings";
import { SetupPage } from "@/pages/setup";
import { TodayPage } from "@/pages/today";
import { basePath } from "@/shared/lib";
import { queryClient } from "../providers/query";

export const router = createRouter({
  history: createWebHistory(basePath),
  routes: [
    { path: "/login", name: "login", component: LoginPage },
    { path: "/setup", name: "setup", component: SetupPage },
    { path: "/", name: "today", component: TodayPage },
    { path: "/settings", name: "settings", component: SettingsPage },
    { path: "/settings/security", name: "security", component: SecurityPage },
  ],
});

// Every route but login needs a session, and until first-run setup is done every route but
// login and setup leads to setup (05, "Information architecture").
router.beforeEach(async (to) => {
  if (to.name === "login") return true;
  const me = await queryClient.fetchQuery(meQuery);
  if (!me) return { name: "login", query: { next: to.fullPath } };
  const inSetup = me.must_change_password || !me.setup_completed;
  return inSetup && to.name !== "setup" ? { name: "setup" } : true;
});
