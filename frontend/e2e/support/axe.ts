import AxeBuilder from "@axe-core/playwright";
import { expect, type Page } from "@playwright/test";

// WCAG 2.2 AA, the level 05-ux-and-design.md, "Accessibility", commits to.
export async function checkA11y(page: Page): Promise<void> {
  // Colours are measured at rest, not halfway through a fade; a skeleton or spinner never ends.
  await page.evaluate(() =>
    Promise.allSettled(
      document
        .getAnimations()
        .filter((a) => a.effect?.getComputedTiming().endTime !== Infinity)
        .map((a) => a.finished),
    ),
  );
  const { violations } = await new AxeBuilder({ page })
    .withTags(["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa"])
    .analyze();
  expect(
    violations,
    `axe found WCAG 2.2 AA violations on ${page.url()}`,
  ).toEqual([]);
}

// One screen at both mockup widths in both themes; the owner's theme is `system`, so the
// emulated OS preference picks the palette (05, "Accessibility").
export async function sweep(page: Page, path: string): Promise<void> {
  for (const width of [390, 1280]) {
    for (const theme of ["light", "dark"] as const) {
      await page.setViewportSize({ width, height: 800 });
      await page.emulateMedia({ colorScheme: theme });
      await page.goto(path);
      await expect(page.getByRole("heading", { level: 1 })).toBeVisible();
      await page.waitForLoadState("networkidle");
      await expect(
        page.locator("html"),
        `${path} at ${width} px follows the ${theme} OS preference`,
      ).toHaveAttribute("data-theme", theme);
      await checkA11y(page);
    }
  }
}
