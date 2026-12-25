import {
  type APIRequestContext,
  expect,
  type Page,
  test,
} from "@playwright/test";
import { checkA11y } from "./support/axe";
import { type Owner, serveFreshBinary } from "./support/server";
import { completeSetup } from "./support/setup";

const wtrain = serveFreshBinary();
test.use({ permissions: ["clipboard-read", "clipboard-write"] });

// Both tests share the file's owner, whose setup may run only once.
let ready: Promise<Owner> | undefined;
function setUp(request: APIRequestContext): Promise<Owner> {
  ready ??= completeSetup(request, wtrain().owner);
  return ready;
}

async function logIn(page: Page, owner: Owner) {
  await page.goto("./login");
  await page.getByLabel("Username").fill(owner.username);
  await page.getByLabel("Password").fill(owner.password);
  await page.getByRole("button", { name: "Log in" }).click();
  await expect(
    page.getByRole("heading", { level: 1, name: "Today" }),
  ).toBeVisible();
}

async function openSecurity(page: Page) {
  await page.goto("./settings");
  await page.getByRole("link", { name: "Sessions and API tokens" }).click();
  await expect(
    page.getByRole("heading", { level: 1, name: "Security" }),
  ).toBeVisible();
}

test("create an API token, use it, then revoke it", async ({
  page,
  request,
  playwright,
}) => {
  const owner = await setUp(request);
  await logIn(page, owner);
  await openSecurity(page);
  await checkA11y(page);

  await page.getByLabel("Name").fill("export-script");
  await page.getByRole("checkbox", { name: /^Read/ }).check();
  await page.getByRole("button", { name: "Create token" }).click();
  const field = page.getByRole("textbox", { name: "New token" });
  await expect(field).toHaveValue(/^wtr_[A-Za-z0-9_-]{43}$/);
  await expect(field).toHaveAttribute("readonly");
  await expect(field).toHaveAccessibleDescription(
    "Copy it now. You won't see it again.",
  );
  await page.getByRole("button", { name: "Copy" }).click();
  await expect(page.getByRole("button", { name: "Copied" })).toBeVisible();
  await checkA11y(page);
  const token = await field.inputValue();
  expect(
    await page.evaluate(() => navigator.clipboard.readText()),
    "Copy puts the token on the clipboard",
  ).toBe(token);

  // A client of its own, so no session cookie rides along with the token.
  const api = await playwright.request.newContext({
    baseURL: wtrain().url,
    extraHTTPHeaders: { Authorization: `Bearer ${token}` },
  });
  expect((await api.get("api/v1/openapi.json")).status(), "scope read").toBe(
    200,
  );
  const refused = await api.post("api/v1/tokens", {
    data: { name: "more", scopes: ["admin"], expires_at: null },
  });
  expect(refused.status(), "a read token cannot create tokens").toBe(403);
  expect((await refused.json()).error.code).toBe("forbidden");
  const password = await api.put("api/v1/auth/password", {
    data: { current_password: owner.password, new_password: "x".repeat(12) },
  });
  expect(password.status(), "password needs a browser session").toBe(403);
  expect((await password.json()).error.code).toBe("session_required");

  await page.reload();
  const tokens = page.getByRole("list", { name: "API tokens" });
  await expect(
    page.getByRole("textbox", { name: "New token" }),
    "the plaintext is shown only once",
  ).toHaveCount(0);
  await expect(tokens.getByText(`wtr_${token.slice(4, 12)}…`)).toBeVisible();
  await expect(tokens.getByText("Scopes: read")).toBeVisible();
  await expect(tokens.getByText(/^Last used /)).toBeVisible();

  await tokens.getByRole("button", { name: "Revoke" }).click();
  await expect(tokens.getByText("Revoked")).toBeVisible();
  await expect(
    tokens.getByRole("button", { name: "Revoke" }),
    "a revoked token cannot be revoked again",
  ).toHaveCount(0);
  await checkA11y(page);
  expect(
    (await api.get("api/v1/openapi.json")).status(),
    "a revoked token gets 401",
  ).toBe(401);
  await api.dispose();
});

// I57-1: what browsers send, and the name that tells their sessions apart.
const webkit = "AppleWebKit/537.36 (KHTML, like Gecko)";
const windows = "Mozilla/5.0 (Windows NT 10.0; Win64; x64)";
const android = "Mozilla/5.0 (Linux; Android 10; K)";
const iPhone =
  "Mozilla/5.0 (iPhone; CPU iPhone OS 18_7 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko)";
const browsers = {
  "Edge on Windows": `${windows} ${webkit} Chrome/143.0.0.0 Safari/537.36 Edg/143.0.0.0`,
  "Opera on Windows": `${windows} ${webkit} Chrome/142.0.0.0 Safari/537.36 OPR/126.0.0.0`,
  "Chrome on Android": `${android} ${webkit} Chrome/143.0.0.0 Mobile Safari/537.36`,
  "Samsung Internet on Android": `${android} ${webkit} SamsungBrowser/29.0 Chrome/136.0.0.0 Mobile Safari/537.36`,
  "Chrome on iPhone": `${iPhone} CriOS/143.0.7499.92 Mobile/15E148 Safari/604.1`,
  "Opera on iPhone": `${iPhone} Version/18.7 Mobile/15E148 Safari/604.1 OPT/6.0.0`,
  // WTrain opened from the home screen.
  "App on iPhone": `${iPhone} Mobile/15E148`,
  "Safari on macOS":
    "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/26.1 Safari/605.1.15",
  "Firefox on Linux":
    "Mozilla/5.0 (X11; Linux x86_64; rv:145.0) Gecko/20100101 Firefox/145.0",
  "training-script/1.0": "training-script/1.0",
};

test("log out another device, then this one", async ({
  page,
  request,
  browser,
}) => {
  const owner = await setUp(request);
  await logIn(page, owner);
  const phone = await browser.newContext({
    baseURL: wtrain().url,
    userAgent: `${iPhone} Version/26.1 Mobile/15E148 Safari/604.1`,
  });
  for (const agent of Object.values(browsers)) {
    const login = await phone.request.post("api/v1/auth/login", {
      data: owner,
      headers: { "User-Agent": agent },
    });
    expect(login.status(), `login as ${agent}`).toBe(200);
  }
  const phoneLogin = await phone.request.post("api/v1/auth/login", {
    data: owner,
  });
  expect(phoneLogin.status(), "the phone's login").toBe(200);

  await openSecurity(page);
  const sessions = page.getByRole("list", { name: "Sessions" });
  for (const name of Object.keys(browsers))
    await expect(
      sessions.getByText(name, { exact: true }),
      `${name} is told apart from the others`,
    ).toHaveCount(1);
  const rows = sessions.getByRole("listitem");
  await expect(rows.first(), "this device first").toContainText("This device");
  await expect(rows.first()).toContainText("Chrome on Windows");
  const phoneRow = rows.filter({ hasText: "Safari on iPhone" });
  await expect(phoneRow).toContainText(/Last seen /);
  await checkA11y(page);

  await phoneRow.getByRole("button", { name: "Log out" }).click();
  await expect(phoneRow).toHaveCount(0);
  expect(
    (await phone.request.get("api/v1/auth/me")).status(),
    "the phone's next request gets 401",
  ).toBe(401);
  await phone.close();

  await rows
    .filter({ hasText: "This device" })
    .getByRole("button", { name: "Log out" })
    .click();
  await expect(page, "logging out this device opens login").toHaveURL(
    /\/login$/,
  );
  expect((await page.request.get("api/v1/auth/me")).status()).toBe(401);
});
