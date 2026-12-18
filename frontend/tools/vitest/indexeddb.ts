import "fake-indexeddb/auto";
import { IDBFactory } from "fake-indexeddb";
import { beforeEach } from "vitest";

// jsdom has no IndexedDB; each test starts with an empty one, so no queued write leaks between tests.
beforeEach(() => {
  globalThis.indexedDB = new IDBFactory();
});
