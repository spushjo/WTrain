import { createRouter, createWebHistory } from "vue-router";
import { meQuery } from "@/entities/owner";
import { LoginPage } from "@/pages/login";
import { TodayPage } from "@/pages/today";
import { basePath } from "@/shared/lib";
import { queryClient } from "../providers/query";

export const router = createRouter({
  history: createWebHistory(basePath),
  routes: [
    { path: "/login", name: "login", component: LoginPage },
    { path: "/", name: "today", component: TodayPage },
  ],
});

// Every route but login needs a session; without one, login returns here afterwards (05, "Information architecture").
router.beforeEach(async (to) => {
  if (to.name === "login") return true;
  const me = await queryClient.fetchQuery(meQuery);
  return me ? true : { name: "login", query: { next: to.fullPath } };
});
