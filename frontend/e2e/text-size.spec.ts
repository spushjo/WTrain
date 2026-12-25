import { expect, test } from "@playwright/test";
import { seedHistory } from "./support/seed";
import { serveFreshBinary } from "./support/server";
import { completeSetup } from "./support/setup";

// The reader's own text size, 200 % of the usual 16 px, which rem breakpoints follow too.
test.use({
  launchOptions: { args: ["--blink-settings=defaultFontSize=32"] },
});
const wtrain = serveFreshBinary();

// 05, "Accessibility": text resizes to 200 % without loss, also on a phone (I57-3).
test("nothing leaves the screen at 200 % text", async ({ page, request }) => {
  await page.setViewportSize({ width: 375, height: 667 });
  await page.goto("./login");
  await expect(page.locator("html")).toHaveCSS("font-size", "32px");
  const owner = await completeSetup(request, wtrain().owner);
  const ids = await seedHistory(page, owner);

  const outside = () =>
    page.locator("main").evaluate((main) => {
      const width = document.documentElement.clientWidth;
      return [...main.querySelectorAll("a, button, h1, h2, p, input, output")]
        // The sessions table scrolls inside its panel.
        .filter((e) => !e.closest("table") && e.getClientRects().length > 0)
        .filter((e) => {
          const { left, right } = e.getBoundingClientRect();
          return left < -1 || right > width + 1;
        })
        .map((e) => e.getAttribute("aria-label") ?? e.textContent?.trim());
    });
  const sideways = () =>
    page.evaluate(
      () =>
        document.documentElement.scrollWidth -
        document.documentElement.clientWidth,
    );
  const soft = expect.configure({ soft: true });
  const screens = {
    Today: "./",
    History: "./history",
    Exercises: "./exercises",
    "New exercise": "./exercises/new",
    "Exercise progress": `./exercises/${ids["pull-up"]}`,
    Settings: "./settings",
    Security: "./settings/security",
    Data: "./settings/data",
  };
  const check = async (name: string) => {
    for (const width of [375, 320]) {
      await page.setViewportSize({ width, height: 667 });
      // Polled, as the chart places its readout one frame after a resize.
      await soft.poll(outside, `${name}, ${width} px`).toEqual([]);
      await soft
        .poll(sideways, `${name} scrolls sideways at ${width} px`)
        .toBe(0);
    }
  };
  for (const [name, path] of Object.entries(screens)) {
    await page.goto(path);
    await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
    await page.waitForLoadState("networkidle");
    await check(name);
  }
  await page.goto("./");
  await page.getByRole("button", { name: "Start pull-up" }).click();
  await page.getByRole("button", { name: /^Log set 1 / }).click();
  await expect(page.getByRole("timer")).toBeVisible();
  await check("Log session");
});
