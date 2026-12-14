import type { Preview } from "@storybook/vue3-vite";
import "../src/app/styles/index.css";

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
