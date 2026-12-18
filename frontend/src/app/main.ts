import { VueQueryPlugin } from "@tanstack/vue-query";
import { createPinia } from "pinia";
import { createApp } from "vue";
import { i18n } from "@/shared/i18n";
import App from "./App.vue";
import { queryClient } from "./providers/query";
import { router } from "./router";
import { registerServiceWorker } from "./sw/register";
import "./styles/index.css";

createApp(App)
  .use(i18n)
  .use(createPinia())
  .use(VueQueryPlugin, { queryClient })
  .use(router)
  .mount("#app");

if (import.meta.env.PROD && "serviceWorker" in navigator)
  registerServiceWorker(router, queryClient);
