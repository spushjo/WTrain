import { expect, test } from "@playwright/test";
import { checkA11y } from "./support/axe";
import { serveFreshBinary } from "./support/server";
import { completeSetup } from "./support/setup";

const wtrain = serveFreshBinary();

test("redirects to login, refuses wrong credentials, then returns to the page it came from", async ({
  page,
  context,
  request,
}) => {
  const owner = await completeSetup(request, wtrain().owner);
  await page.goto("./?from=e2e");
  await expect(
    page,
    "a signed-out visit must land on login with the route in next",
  ).toHaveURL(
    (url) =>
      url.pathname === "/k3d9x2qv/login" &&
      url.searchParams.get("next") === "/?from=e2e",
  );
  await expect(
    page.getByRole("heading", { level: 1, name: "Log in to WTrain" }),
  ).toBeVisible();
  await checkA11y(page);

  await page.getByLabel("Username").fill(owner.username);
  await page.getByLabel("Password").fill("not-the-password");
  await page.getByRole("button", { name: "Log in" }).click();
  const message = page.getByRole("alert");
  await expect(message).toHaveText("That username and password don't match.");
  await expect(message, "focus must move to the message").toBeFocused();
  await checkA11y(page);

  await page.getByLabel("Password").fill(owner.password);
  await page.getByRole("button", { name: "Log in" }).click();
  await expect(page, "login must return to next").toHaveURL(
    new URL("./?from=e2e", wtrain().url).href,
  );
  await expect(
    page.getByRole("heading", { level: 1, name: "Today" }),
  ).toBeVisible();

  const [session] = (await context.cookies()).filter(
    (c) => c.name === "wtrain_session",
  );
  expect(session, "the session cookie's flags").toMatchObject({
    httpOnly: true,
    sameSite: "Strict",
    path: "/k3d9x2qv/",
    secure: false,
  });
  await page.reload();
  await expect(
    page.getByRole("heading", { level: 1, name: "Today" }),
    "the session must survive a reload",
  ).toBeVisible();
});

test("keeps the API private and health public", async ({ request }) => {
  const openapi = await request.get("api/v1/openapi.json");
  expect(openapi.status(), "openapi.json without a session").toBe(401);
  expect((await openapi.json()).error.code).toBe("unauthenticated");
  expect((await request.get("healthz")).status(), "healthz").toBe(200);
});
