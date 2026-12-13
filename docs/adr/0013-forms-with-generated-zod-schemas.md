# ADR-0013: Validate forms with the generated Zod schemas, without a form library

Status: Accepted. Date: 2026-12-13.

Summary: Forms validate with the Zod schemas generated from the Go request structs, using a small `useForm` composable, and no form library.
Read this when: you build or change a form, or are tempted to add vee-validate or another form library.

## Context

The API's request shapes are already generated as Zod schemas (ADR-0015). The app has about eight small forms. Duplicating validation rules by hand would drift from the server.

## Decision

`frontend/src/composables/useForm.ts` takes a generated schema and initial values, exposes reactive values, per-field errors from `schema.safeParse`, submit state, and maps the server's `fields[]` errors onto the same fields. Messages come from `api.field.<code>` translation keys, so client and server errors read the same.

## Alternatives considered

vee-validate with `@vee-validate/zod` was rejected because that adapter declares a peer dependency on Zod 3 while the project uses Zod 4. FormKit was rejected as heavy and opinionated about markup, which conflicts with BEM blocks.

## Consequences

About sixty lines of composable replace a dependency. Changing a constraint in Go changes the form after `make gen`.

## Sources checked

npm metadata for @vee-validate/zod (peerDependencies zod ^3) and zod 4.6.7.
