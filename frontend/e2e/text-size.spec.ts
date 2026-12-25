import { expect, test } from "@playwright/test";
import { history, seedHistory } from "./support/seed";
import { serveFreshBinary } from "./support/server";
import { completeSetup } from "./support/setup";

const wtrain = serveFreshBinary();

// The browser's text size and the phone's width. A rem breakpoint follows both.
const phones = [
  { text: 200, width: 375 },
  { text: 200, width: 320 },
  { text: 150, width: 390 },
  { text: 150, width: 360 },
  { text: 125, width: 320 },
];

// 05, "Accessibility": text resizes to 200 % without loss, also on a phone (I57-3).
test("nothing leaves the screen when the text is enlarged", async ({
  page,
  request,
}) => {
  test.setTimeout(90_000);
  const browser = await page.context().newCDPSession(page);
  const outside = () =>
    page.evaluate(() => {
      const width = document.documentElement.clientWidth;
      return [
        ...document.querySelectorAll("a, button, h1, h2, p, input, output"),
      ]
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
  const check = async (screen: string) => {
    await expect(page.locator("h1")).toBeVisible();
    await page.waitForLoadState("networkidle");
    for (const { text, width } of phones) {
      const standard = (16 * text) / 100;
      await browser.send("Page.setFontSizes", { fontSizes: { standard } });
      await page.setViewportSize({ width, height: 667 });
      await expect(page.locator("html")).toHaveCSS("font-size", `${standard}px`);
      const at = `${screen}, ${width} px, text at ${text} %`;
      // Polled, as the chart places its readout one frame after a resize.
      await soft.poll(outside, `${at}: outside the screen`).toEqual([]);
      await soft.poll(sideways, `${at}: scrolls sideways`).toBe(0);
    }
  };

  await page.goto("./login");
  await check("Login");
  const owner = await completeSetup(request, wtrain().owner);
  const ids = await seedHistory(page, owner);
  const newest = history.workouts.at(-1)!.id;
  for (const [screen, path] of Object.entries({
    Setup: "./setup",
    Today: "./",
    History: "./history",
    Workout: `./workouts/${newest}`,
    Exercises: "./exercises",
    "Exercise form": `./exercises/${ids["pull-up"]}/edit`,
    "Exercise progress": `./exercises/${ids["pull-up"]}`,
    Settings: "./settings",
    Security: "./settings/security",
    Data: "./settings/data",
    "Not found": "./nothing-here",
  })) {
    await page.goto(path);
    await check(screen);
  }
  await page.goto(`./workouts/${newest}`);
  await page.getByRole("button", { name: "Edit" }).click();
  await check("Workout, edit");
  await page.goto("./");
  await page.getByRole("button", { name: "Choose another" }).click();
  await check("Exercise picker");
  await page.goto("./");
  await page.getByRole("button", { name: "Start pull-up" }).click();
  await page.getByRole("button", { name: /^Log set 1 / }).click();
  await expect(page.getByRole("timer")).toBeVisible();
  await check("Log session");
});
