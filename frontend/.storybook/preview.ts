import { type Preview, setup } from "@storybook/vue3-vite";
import { QueryClient, VueQueryPlugin } from "@tanstack/vue-query";
import { createPinia } from "pinia";
import { createMemoryHistory, createRouter } from "vue-router";
import { i18n } from "../src/shared/i18n";
import "../src/app/styles/index.css";

// Links resolve the app's route names; each route shows only its title.
const routes = Object.entries({
  today: "/",
  history: "/history",
  workout: "/workouts/:id",
  exercises: "/exercises",
  "exercise-new": "/exercises/new",
  exercise: "/exercises/:id",
  settings: "/settings",
}).map(([name, path]) => ({
  path,
  name,
  component: { template: `<h1>${name}</h1>` },
}));

// Feature components take their copy from the shared catalogue, as in the app.
setup((app) => {
  app.use(i18n);
  app.use(createPinia());
  app.use(createRouter({ history: createMemoryHistory(), routes }));
  app.use(VueQueryPlugin, { queryClient: new QueryClient() });
});

// Every story renders once per theme, so one axe run covers light and dark. A modal hides all
// but itself, so a dialog story names one theme in parameters.theme and has a story per theme.
const preview: Preview = {
  // The fixture's as-of day, or its dates carry their year from January on.
  beforeEach: () => {
    const now = Date.now;
    Date.now = () => Date.parse("2026-12-13T12:00:00Z");
    return () => {
      Date.now = now;
    };
  },
  decorators: [
    (_, { parameters }) => ({
      template: parameters.theme
        ? `<div class="sb-theme" data-theme="${parameters.theme as string}"><story /></div>`
        : `<div class="sb-themes">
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
