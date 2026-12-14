// The server rewrites <base href> to WTRAIN_BASE_PATH, so the base is read at run time, never hard-coded.
export const basePath = new URL(document.baseURI).pathname;
