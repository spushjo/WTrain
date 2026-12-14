import { createI18n } from "vue-i18n";
import enUS from "../../../../internal/i18n/translation/en-US.json";

// The one catalogue, shared with Go (05-ux-and-design.md, "Screens"; A-08).
export const i18n = createI18n({
  legacy: false,
  locale: "en-US",
  fallbackLocale: "en-US",
  messages: { "en-US": enUS },
});
