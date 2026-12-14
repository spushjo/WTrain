// @vitest-environment jsdom
import { describe, expect, it } from "vitest";
import { z } from "zod";
import {
  ApiError,
  ChangePasswordRequestSchema,
  CreateTokenRequestSchema,
} from "@/shared/api";
import { useForm } from "./useForm";

function passwordForm(next: string) {
  return useForm(ChangePasswordRequestSchema, {
    current_password: "7kQm2xPw9rTn4vBz6hJc",
    new_password: next,
  });
}

describe("useForm", () => {
  it("shows the generated schema's length rule as the api.field copy and sends nothing", async () => {
    const form = passwordForm("eleven char");
    let sent = false;
    await form.submit(async () => {
      sent = true;
    });
    expect(sent, "a value the schema refuses must not be sent").toBe(false);
    expect(form.errors.value).toEqual({
      new_password: "Use at least 12 characters.",
    });
  });

  it("reads an empty string the schema needs as required, like the server", async () => {
    const form = useForm(CreateTokenRequestSchema, {
      name: "",
      scopes: ["read"],
      expires_at: null,
    });
    await form.submit(async () => {});
    expect(form.errors.value).toEqual({ name: "This is required." });
  });

  it("puts the server's fields[] on the same fields", async () => {
    const form = passwordForm("a long sentence of my own");
    await form.submit(async () => {
      throw new ApiError(
        400,
        "validation_failed",
        "api.error.validation_failed",
        [{ field: "new_password", code: "same_as_current", params: {} }],
      );
    });
    expect(form.errors.value).toEqual({
      new_password: "Choose a password different from your current one.",
    });
  });

  it("sends the parsed values, clears earlier errors and reports busy while sending", async () => {
    const form = passwordForm("eleven char");
    await form.submit(async () => {});
    form.values.new_password = "a long sentence of my own";
    const busyWhileSending: boolean[] = [];
    let sent: unknown;
    await form.submit(async (body) => {
      busyWhileSending.push(form.busy.value);
      sent = body;
    });
    expect(sent).toEqual({
      current_password: "7kQm2xPw9rTn4vBz6hJc",
      new_password: "a long sentence of my own",
    });
    expect(form.errors.value, "a sent form keeps no stale error").toEqual({});
    expect(busyWhileSending).toEqual([true]);
    expect(form.busy.value, "busy ends with the request").toBe(false);
  });

  it("shows a refinement's message on its path", async () => {
    const schema = z
      .object({ a: z.string(), b: z.string() })
      .refine((v) => v.a === v.b, { path: ["b"], message: "They differ." });
    const form = useForm(schema, { a: "x", b: "y" });
    await form.submit(async () => {});
    expect(form.errors.value).toEqual({ b: "They differ." });
  });

  it("rethrows an error that names no field, for the form to show", async () => {
    const form = passwordForm("a long sentence of my own");
    const wrong = new ApiError(
      401,
      "invalid_credentials",
      "api.error.invalid_credentials",
    );
    await expect(
      form.submit(async () => {
        throw wrong;
      }),
    ).rejects.toBe(wrong);
    expect(form.busy.value).toBe(false);
  });
});
