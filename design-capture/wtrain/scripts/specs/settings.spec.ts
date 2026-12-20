import {
  type APIRequestContext,
  expect,
  type Page,
  test,
} from "@playwright/test";
import {
  api,
  asOf,
  captureGeneric,
  completeSetup,
  serveFreshBinary,
  settled,
  shoot,
} from "./lib";

// completeSetup, then sign the browser in; the setup request's own session is logged out so the
// Security list holds only the sessions a state asks for. Returns the owner's current credentials.
async function signIn(
  page: Page,
  request: APIRequestContext,
  owner: { username: string; password: string },
  { pinClock }: { pinClock: boolean },
) {
  const fresh = await completeSetup(request, owner);
  const me = await (await request.get("api/v1/auth/me")).json();
  await request.post("api/v1/auth/logout", {
    headers: { "X-CSRF-Token": me.csrf_token },
  });
  const login = await page.request.post("api/v1/auth/login", { data: fresh });
  if (login.status() !== 200) throw new Error(`login ${login.status()}`);
  if (pinClock) await page.clock.install({ time: new Date(asOf) });
  return fresh;
}

async function blur(page: Page) {
  await page
    .locator(":focus")
    .evaluate((el) => (el as HTMLElement).blur(), undefined, { timeout: 1_000 })
    .catch(() => {});
}

test.describe("settings, data and not found", () => {
  const wtrain = serveFreshBinary();

  test("settings states", async ({ page, context, request }) => {
    const owner = await signIn(page, request, wtrain().owner, { pinClock: true });

    await page.goto("./settings");
    await expect(page.getByRole("heading", { level: 1, name: "Settings" })).toBeVisible();
    await settled(page);
    await shoot(page, "settings--default");

    await page.getByRole("radio", { name: "Imperial (lb)" }).click();
    await expect(page.getByText("Saved.")).toBeVisible();
    await blur(page);
    await shoot(page, "settings--saved");

    // The PATCH answers 500: the error replaces the confirmation and the stored choice comes back.
    await page.route("**/api/v1/profile", (route) =>
      route.request().method() === "PATCH"
        ? route.fulfill({
            status: 500,
            contentType: "application/json",
            body: JSON.stringify({
              error: {
                code: "internal",
                message_key: "api.error.internal",
                message: "Something went wrong on the server.",
                fields: [],
                request_id: "capture",
              },
            }),
          })
        : route.fallback(),
    );
    await page.getByRole("radio", { name: "Metric (kg)" }).click();
    await expect(page.getByText("Saved.")).toHaveCount(0);
    await expect(page.getByText("Something went wrong on the server.")).toBeVisible();
    await blur(page);
    await page.waitForTimeout(300);
    await shoot(page, "settings--save-refused", {
      note: "PATCH /profile answered 500 by the capture (route fulfilled)",
    });
    await page.unroute("**/api/v1/profile");

    // Change password: confirm differs.
    await page.reload();
    await settled(page);
    await page.getByLabel("Current password").fill(owner.password);
    await page.getByLabel("New password", { exact: true }).fill("a brand new long sentence");
    await page.getByLabel("Confirm new password").fill("a brand new long sentence!");
    await page.getByRole("button", { name: "Change password" }).click();
    await expect(page.getByText("The new passwords don't match.")).toBeVisible();
    await blur(page);
    await page.waitForTimeout(300);
    await shoot(page, "settings--password-mismatch");

    // The generic states before the password changes (it logs other devices out).
    await captureGeneric(context, "settings", "./settings");

    await page.reload();
    await settled(page);
    await page.getByLabel("Current password").fill(owner.password);
    await page.getByLabel("New password", { exact: true }).fill("a brand new long sentence");
    await page.getByLabel("Confirm new password").fill("a brand new long sentence");
    await page.getByRole("button", { name: "Change password" }).click();
    await expect(
      page.getByText("Password changed. Your other devices have been logged out."),
    ).toBeVisible();
    await blur(page);
    await page.waitForTimeout(300);
    await shoot(page, "settings--password-changed");

    await page.goto("./settings/data");
    await expect(page.getByRole("heading", { level: 1, name: "Data" })).toBeVisible();
    await settled(page);
    await shoot(page, "data--default");

    await page.goto("./no/such/page");
    await expect(page.getByRole("heading", { level: 1, name: "Page not found" })).toBeVisible();
    await settled(page);
    await shoot(page, "not-found--default");
  });
});

test.describe("security with sessions and tokens", () => {
  const wtrain = serveFreshBinary();
  test.use({ permissions: ["clipboard-read", "clipboard-write"] });

  test("security states", async ({ page, context, request, browser, playwright }) => {
    const owner = await signIn(page, request, wtrain().owner, { pinClock: false });

    // A second device.
    const phone = await browser.newContext({
      baseURL: wtrain().url,
      userAgent:
        "Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Mobile/15E148 Safari/604.1",
    });
    expect((await phone.request.post("api/v1/auth/login", { data: owner })).status()).toBe(200);

    // Three tokens; two have been used once.
    const created: Record<string, { token: string; api_token: { id: string } }> = {};
    for (const [name, scopes] of [
      ["export-script", ["read"]],
      ["home-assistant", ["read", "write"]],
      ["backup-cron", ["admin"]],
    ] as const)
      created[name] = (await api(page, "post", "tokens", { name, scopes, expires_at: null }))
        .body as (typeof created)[string];
    for (const [name, path] of [
      ["export-script", "api/v1/openapi.json"],
      ["backup-cron", "api/v1/tokens"],
    ]) {
      const client = await playwright.request.newContext({
        baseURL: wtrain().url,
        extraHTTPHeaders: { Authorization: `Bearer ${created[name].token}` },
      });
      expect((await client.get(path)).status(), `${name} GET ${path}`).toBe(200);
      await client.dispose();
    }

    const openSecurity = async () => {
      await page.goto("./settings/security");
      await expect(page.getByRole("heading", { level: 1, name: "Security" })).toBeVisible();
      await settled(page);
    };
    await openSecurity();
    await expect(page.getByRole("list", { name: "Sessions" }).getByRole("listitem")).toHaveCount(2);
    await shoot(page, "security--default");

    await page.getByLabel("Name").fill("garmin-sync");
    await page.getByRole("checkbox", { name: /^Read/ }).check();
    await page.getByRole("checkbox", { name: /^Write/ }).check();
    await page.getByRole("button", { name: "Create token" }).click();
    await expect(page.getByRole("textbox", { name: "New token" })).toHaveValue(/^wtr_/);
    await blur(page);
    await page.waitForTimeout(300);
    await shoot(page, "security--token-created");

    await page.getByRole("button", { name: "Copy" }).click();
    await expect(page.getByRole("button", { name: "Copied" })).toBeVisible();
    await blur(page);
    await page.waitForTimeout(300);
    await shoot(page, "security--token-copied");

    // One token revoked, one past its expiry (the server refuses a past expires_at, so it is
    // created a few seconds ahead and left to expire).
    await api(page, "delete", `tokens/${created["home-assistant"].api_token.id}`);
    await api(page, "post", "tokens", {
      name: "trial-import",
      scopes: ["write"],
      expires_at: new Date(Date.now() + 3_000).toISOString(),
    });
    await page.waitForTimeout(4_500);
    await openSecurity();
    await expect(page.getByText("Revoked")).toBeVisible();
    await expect(page.getByText("Expired")).toBeVisible();
    await shoot(page, "security--revoked-expired", {
      note: "the expired token was created through the API with an expiry 3 s ahead, then left to expire",
    });

    await captureGeneric(context, "security", "./settings/security");
    await phone.close();
  });
});

test.describe("security without tokens", () => {
  const wtrain = serveFreshBinary();

  test("no tokens, unknown browser", async ({ page, request }) => {
    const owner = await signIn(page, request, wtrain().owner, { pinClock: false });
    await page.goto("./settings/security");
    await expect(page.getByRole("heading", { level: 1, name: "Security" })).toBeVisible();
    await settled(page);
    await expect(page.getByText("No API tokens yet.")).toBeVisible();
    await shoot(page, "security--no-tokens");

    // A session whose login sent an empty User-Agent (Node's fetch, header set to "").
    const res = await fetch(new URL("api/v1/auth/login", wtrain().url), {
      method: "POST",
      headers: { "content-type": "application/json", "user-agent": "" },
      body: JSON.stringify(owner),
    });
    expect(res.status).toBe(200);
    await page.reload();
    await settled(page);
    await expect(page.getByText("Unknown browser")).toBeVisible();
    await shoot(page, "security--unknown-browser");
  });
});
