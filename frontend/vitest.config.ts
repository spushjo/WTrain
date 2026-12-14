import { defineConfig, mergeConfig } from "vitest/config";
import viteConfig from "./vite.config";

// Projects by segment (frontend/CLAUDE.md, "Tests"); the component project arrives with the first jsdom test.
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
              "src/shared/ui/*.test.ts",
              "tools/**/*.test.ts",
            ],
          },
        },
      ],
    },
  }),
);
