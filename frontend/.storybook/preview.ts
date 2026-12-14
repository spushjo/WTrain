import { type Preview, setup } from "@storybook/vue3-vite";
import { i18n } from "../src/shared/i18n";
import "../src/app/styles/index.css";

// Feature components take their copy from the shared catalogue, as in the app.
setup((app) => {
  app.use(i18n);
});

// Every story renders once per theme, so one axe run covers light and dark.
const preview: Preview = {
  decorators: [
    () => ({
      template: `<div class="sb-themes">
        <div class="sb-theme" data-theme="light"><story /></div>
        <div class="sb-theme" data-theme="dark"><story /></div>
      </div>`,
    }),
  ],
  parameters: {
    layout: "fullscreen",
    a11y: {
      test: "error",
      options: {
        runOnly: {
          type: "tag",
          values: ["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa"],
        },
      },
    },
  },
};

export default preview;
