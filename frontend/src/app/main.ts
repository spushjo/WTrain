import { createApp } from "vue";
import { i18n } from "@/shared/i18n";
import App from "./App.vue";
import "./styles/index.css";

createApp(App).use(i18n).mount("#app");
