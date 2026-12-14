# ADR-0015: One route registry generates the router, the OpenAPI document and the frontend types

Status: Accepted. Date: 2026-12-13.

Summary: `internal/web/routes.go` lists every route once with its method, path, scope, handler, request and response types; Gin, the OpenAPI document, the TypeScript types and the Zod schemas are generated from it, and a contract test keeps 04-api.md in step.
Read this when: you add or change an endpoint or a request or response struct.

## Context

3x-ui serves an OpenAPI document from its route definitions. Without one source, the router, the documentation and the client drift, and agents fix one and forget the others.

## Decision

The registry is a slice of `Route{Method, Path, Scope, Handler, Request, Response, Summary}`; `server.go` builds Gin from it; `tools/openapigen` writes `frontend/src/shared/api/generated/types.ts`, `frontend/src/shared/api/generated/zod.ts` and `internal/web/openapi/openapi.json`; `make gen-check` fails on stale output; `TestRouteRegistryContract` compares the registry with Gin in both directions, requires every registry route to be a row of 04-api.md's endpoint tables, and requires every row whose Feature column names a passing feature to be in the registry (04-api.md, "Keeping code, generated types and this document in sync").

## Alternatives considered

Writing OpenAPI first and generating Go was rejected: Go generators produce awkward code and the handlers are the real behaviour. Annotations in comments (swag) were rejected because comments drift from code.

## Consequences

Adding an endpoint is one commit touching the registry, a handler, a table row in 04-api.md and the generated files.
