import { defineConfig, devices } from "@playwright/test";

// Run from the repository root:
//   (cd frontend && npx playwright test -c ../design-capture/wtrain/scripts/capture.config.ts [spec])
// The project names are the <viewport> part of each screenshot's name.
const executablePath = process.env.PW_CHROMIUM ?? "/opt/pw-browsers/chromium";

export default defineConfig({
  testDir: "./specs",
  timeout: 600_000,
  expect: { timeout: 15_000 },
  workers: Number(process.env.CAPTURE_WORKERS ?? 4),
  fullyParallel: false,
  reporter: "list",
  use: { trace: "off", serviceWorkers: "block", launchOptions: { executablePath } },
  projects: [
    {
      name: "1280x800",
      use: {
        ...devices["Desktop Chrome"],
        viewport: { width: 1280, height: 800 },
        deviceScaleFactor: 1,
        launchOptions: { executablePath },
      },
    },
    {
      name: "pixel7",
      use: { ...devices["Pixel 7"], launchOptions: { executablePath } },
    },
  ],
});
