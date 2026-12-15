import { defineConfig, devices } from "@playwright/test";

export default defineConfig({
  testDir: "./e2e",
  forbidOnly: true,
  reporter: "list",
  // Each spec file starts its own binary and sets baseURL (e2e/support/server.ts).
  use: { trace: "retain-on-failure" },
  // The accessibility sweep is its own layer and CI job (07, "Accessibility sweep").
  projects: [
    {
      name: "desktop",
      testIgnore: /a11y\.spec\.ts$/,
      use: {
        ...devices["Desktop Chrome"],
        viewport: { width: 1280, height: 800 },
      },
    },
    {
      name: "a11y",
      testMatch: /a11y\.spec\.ts$/,
      use: devices["Desktop Chrome"],
    },
  ],
});
