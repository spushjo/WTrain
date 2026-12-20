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

// A story renders once per theme and accent preset, so one axe run covers all six combinations
// (ADR-0023). The toolbar globals narrow it to one theme and one preset while browsing; a dialog
// story names one theme in parameters.theme, because a modal hides all but itself.
const themes = ["light", "dark"] as const;
const accents = ["classic", "contrast", "ember"] as const;
const all = "all";

const preview: Preview = {
  globalTypes: {
    theme: {
      description: "Theme",
      toolbar: {
        title: "Theme",
        icon: "circlehollow",
        items: [all, ...themes],
        dynamicTitle: true,
      },
    },
    accent: {
      description: "Accent preset",
      toolbar: {
        title: "Accent",
        icon: "paintbrush",
        items: [all, ...accents],
        dynamicTitle: true,
      },
    },
  },
  initialGlobals: { theme: all, accent: all },
  decorators: [
    (_, { parameters, globals }) => {
      const theme = (parameters.theme ?? globals.theme ?? all) as string;
      const accent = (globals.accent ?? all) as string;
      const pickedThemes = theme === all ? themes : [theme];
      const pickedAccents = accent === all ? accents : [accent];
      // A modal story keeps one frame, in the Classic preset unless the toolbar picks another.
      const frames = pickedThemes.flatMap((th) =>
        (parameters.theme && accent === all ? ["classic"] : pickedAccents).map(
          (ac) => ({ th, ac }),
        ),
      );
      const markup = frames
        .map(
          ({ th, ac }) =>
            `<div class="sb-theme" data-theme="${th}" data-accent="${ac}"><story /></div>`,
        )
        .join("");
      return { template: `<div class="sb-themes">${markup}</div>` };
    },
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
