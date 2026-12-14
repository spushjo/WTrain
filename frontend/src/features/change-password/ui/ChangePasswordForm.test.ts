import "@testing-library/jest-dom/vitest";
import { cleanup, render, screen } from "@testing-library/vue";
import userEvent from "@testing-library/user-event";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";
import type { ErrorEnvelope } from "@/shared/api";
import { i18n } from "@/shared/i18n";
import ChangePasswordForm from "./ChangePasswordForm.vue";

const server = setupServer();

function envelope(code: string): ErrorEnvelope {
  return {
    error: {
      code,
      message: "",
      message_key: `api.error.${code}`,
      fields: [],
      request_id: "",
    },
  };
}

async function fillAndSubmit(current: string, next: string, confirm = next) {
  const view = render(ChangePasswordForm, {
    props: { submitLabel: "Continue" },
    global: { plugins: [i18n] },
  });
  const user = userEvent.setup();
  await user.type(screen.getByLabelText("Current password"), current);
  await user.type(screen.getByLabelText("New password"), next);
  await user.type(screen.getByLabelText("Confirm new password"), confirm);
  await user.click(screen.getByRole("button", { name: "Continue" }));
  return view;
}

describe("ChangePasswordForm", () => {
  beforeAll(() => server.listen({ onUnhandledFrame: "error" }));
  afterEach(() => {
    cleanup();
    server.resetHandlers();
  });
  afterAll(() => server.close());

  it("refuses an 11-character password before sending and says why on the field", async () => {
    await fillAndSubmit("7kQm2xPw9rTn4vBz6hJc", "eleven char");
    expect(screen.getByLabelText("New password")).toHaveAccessibleDescription(
      "At least 12 characters. A short sentence works well. Use at least 12 characters.",
    );
    const message = await screen.findByRole("alert");
    expect(message).toHaveTextContent("Some fields need attention.");
    expect(message, "focus must move to the form message").toHaveFocus();
  });

  it("refuses a confirmation that differs from the new password", async () => {
    await fillAndSubmit(
      "7kQm2xPw9rTn4vBz6hJc",
      "a long sentence of my own",
      "a long sentence of my owm",
    );
    expect(
      screen.getByLabelText("Confirm new password"),
    ).toHaveAccessibleDescription("The new passwords don't match.");
  });

  it("sends only the current and new password, then reports the change", async () => {
    let body: unknown;
    server.use(
      http.put("*/api/v1/auth/password", async ({ request }) => {
        body = await request.json();
        return new HttpResponse(null, { status: 204 });
      }),
    );
    const { emitted } = await fillAndSubmit(
      "7kQm2xPw9rTn4vBz6hJc",
      "a long sentence of my own",
    );
    await expect.poll(() => emitted().changed).toHaveLength(1);
    expect(body).toEqual({
      current_password: "7kQm2xPw9rTn4vBz6hJc",
      new_password: "a long sentence of my own",
    });
    expect(screen.getByLabelText("New password")).toHaveValue("");
  });

  it("names a wrong current password on its field", async () => {
    server.use(
      http.put("*/api/v1/auth/password", () =>
        HttpResponse.json(envelope("invalid_credentials"), { status: 401 }),
      ),
    );
    await fillAndSubmit("not the password", "a long sentence of my own");
    await expect
      .poll(() => screen.getByLabelText("Current password"))
      .toHaveAccessibleDescription("That isn't your current password.");
  });

  it("shows the server's reason on the new password field", async () => {
    server.use(
      http.put("*/api/v1/auth/password", () =>
        HttpResponse.json(
          {
            error: {
              ...envelope("validation_failed").error,
              fields: [
                { field: "new_password", code: "same_as_current", params: {} },
              ],
            },
          },
          { status: 400 },
        ),
      ),
    );
    await fillAndSubmit("a long sentence of mine", "a long sentence of mine");
    await expect
      .poll(() => screen.getByLabelText("New password"))
      .toHaveAccessibleDescription(
        "At least 12 characters. A short sentence works well. Choose a password different from your current one.",
      );
  });
});
