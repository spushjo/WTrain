import { fileURLToPath } from "node:url";
import { storybookTest } from "@storybook/addon-vitest/vitest-plugin";
import { playwright } from "@vitest/browser-playwright";
import { defineConfig, mergeConfig } from "vitest/config";
import viteConfig from "./vite.config";

// Projects by segment (.github/claude/frontend.md, "Tests").
export default mergeConfig(
  viteConfig,
  defineConfig({
    test: {
      projects: [
        {
          extends: true,
          test: {
            name: "unit",
            environment: "node",
            include: [
              "src/**/{lib,model,api}/**/*.test.ts",
              "src/app/sw/**/*.test.ts",
              "src/shared/i18n/*.test.ts",
              "src/shared/ui/*.test.ts",
              "tools/**/*.test.ts",
            ],
          },
        },
        {
          extends: true,
          test: {
            name: "component",
            environment: "jsdom",
            include: ["src/**/ui/**/*.test.ts"],
            setupFiles: ["tools/vitest/indexeddb.ts"],
            exclude: ["src/shared/ui/*.test.ts"],
          },
        },
        {
          extends: true,
          plugins: [
            storybookTest({
              configDir: fileURLToPath(
                new URL("./.storybook", import.meta.url),
              ),
            }),
          ],
          test: {
            name: "storybook",
            browser: {
              enabled: true,
              headless: true,
              provider: playwright(),
              instances: [{ browser: "chromium" }],
            },
          },
        },
      ],
    },
  }),
);
