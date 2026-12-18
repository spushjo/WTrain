import "@testing-library/jest-dom/vitest";
import { cleanup, render, screen } from "@testing-library/vue";
import { afterEach, describe, expect, it } from "vitest";
import { nextTick } from "vue";
import { createMemoryHistory, createRouter } from "vue-router";
import type { Connection, OutboxEntry, OutboxStatus } from "@/shared/api";
import { i18n } from "@/shared/i18n";
import { useAnnouncer } from "@/shared/lib";
import ConnectionBanner from "./ConnectionBanner.vue";

afterEach(cleanup);

function entries(n: number): OutboxEntry[] {
  return Array.from({ length: n }, (_, i) => ({
    seq: i + 1,
    method: "PUT",
    path: `sets/${i}`,
    body: {},
    origin: "/workouts/w1/log",
  }));
}

function status(
  connection: Connection,
  pending: number,
  failed = 0,
): OutboxStatus {
  return { connection, pending: entries(pending), failed: entries(failed) };
}

async function renderBanner(initial: OutboxStatus) {
  const router = createRouter({
    history: createMemoryHistory(),
    routes: [
      { path: "/", component: { template: "<h1>Today</h1>" } },
      { path: "/workouts/:id/log", component: { template: "<h1>Log</h1>" } },
      { path: "/login", component: { template: "<h1>Login</h1>" } },
    ],
  });
  await router.push("/workouts/w1/log");
  return render(ConnectionBanner, {
    props: { status: initial },
    global: { plugins: [i18n, router] },
  });
}

const { message } = useAnnouncer();

describe("ConnectionBanner", () => {
  it("shows offline, syncing and failed states", async () => {
    const { container, rerender } = await renderBanner(status("online", 0));
    expect(container, "nothing to say while online").toBeEmptyDOMElement();

    await rerender({ status: status("offline", 2) });
    expect(
      screen.getByText(
        "Offline — 2 sets waiting to sync. Keep logging; nothing is lost.",
      ),
    ).toBeInTheDocument();

    await rerender({ status: status("syncing", 2) });
    expect(screen.getByText("Syncing 2 sets…")).toBeInTheDocument();

    await rerender({ status: status("online", 0, 1) });
    expect(
      screen.getByText(/^1 set couldn't be saved\./),
      "a refused write stays visible once the queue is empty",
    ).toBeInTheDocument();
    expect(
      screen.getByRole("link", { name: "Review" }),
      "Review opens the screen the write was made on, where it can be retried",
    ).toHaveAttribute("href", "/workouts/w1/log");

    await rerender({ status: status("online", 0) });
    expect(container, "gone once nothing is waiting").toBeEmptyDOMElement();
  });

  it("counts one set in the singular", async () => {
    await renderBanner(status("offline", 1));
    expect(
      screen.getByText(
        "Offline — 1 set waiting to sync. Keep logging; nothing is lost.",
      ),
    ).toBeInTheDocument();
  });

  it("says offline before anything else it could say", async () => {
    await renderBanner(status("offline", 1, 2));
    expect(screen.getByText(/^Offline — 1 set/)).toBeInTheDocument();
    expect(screen.queryByText(/couldn't be saved/)).not.toBeInTheDocument();
  });

  it("asks to log in again when the session is gone, keeping every set", async () => {
    await renderBanner(status("signed_out", 3));
    const login = screen.getByRole("link", {
      name: "Signed out — log in again to sync 3 sets. Nothing is lost.",
    });
    expect(
      login,
      "the login screen brings the owner back here (R3-9)",
    ).toHaveAttribute("href", "/login?next=/workouts/w1/log");
  });

  it("announces a change of state once through the polite live region", async () => {
    const { rerender } = await renderBanner(status("online", 0));
    await rerender({ status: status("offline", 1) });
    await nextTick();
    expect(message.value).toBe(
      "Offline — 1 set waiting to sync. Keep logging; nothing is lost.",
    );
    await rerender({ status: status("offline", 2) });
    await nextTick();
    expect(message.value, "a new count is not read out on every set").toBe(
      "Offline — 1 set waiting to sync. Keep logging; nothing is lost.",
    );
    await rerender({ status: status("syncing", 2) });
    await nextTick();
    expect(message.value).toBe("Syncing 2 sets…");
  });
});
