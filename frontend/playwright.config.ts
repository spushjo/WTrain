import { defineConfig, devices } from "@playwright/test";

const mobileOnly = /log-(session|kinds|offline)\.spec\.ts$/;

export default defineConfig({
  testDir: "./e2e",
  forbidOnly: true,
  reporter: "list",
  // Each spec file starts its own binary and sets baseURL (e2e/support/server.ts).
  // Reduced motion makes every transition instant (base.css), so axe never reads a half-faded dialog.
  use: { trace: "retain-on-failure", reducedMotion: "reduce" },
  // The accessibility sweep is its own layer and CI job (07, "Accessibility sweep"); the
  // journeys of 07's table run on the project it names.
  projects: [
    {
      name: "desktop",
      testIgnore: [/a11y\.spec\.ts$/, mobileOnly],
      use: {
        ...devices["Desktop Chrome"],
        viewport: { width: 1280, height: 800 },
      },
    },
    {
      name: "mobile",
      testMatch: mobileOnly,
      use: devices["Pixel 7"],
    },
    {
      name: "a11y",
      testMatch: /a11y\.spec\.ts$/,
      use: devices["Desktop Chrome"],
    },
  ],
});
