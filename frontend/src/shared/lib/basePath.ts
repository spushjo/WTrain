// The server rewrites <base href> to WTRAIN_BASE_PATH, so the base is read at run time, never hard-coded.
// Read on call, not on import, so modules that only pass through @/shared/lib load outside a browser.
export function basePath(): string {
  return new URL(document.baseURI).pathname;
}
