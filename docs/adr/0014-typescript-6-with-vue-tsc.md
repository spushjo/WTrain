# ADR-0014: Pin TypeScript 6.0 with vue-tsc 3, not TypeScript 7

Status: Accepted. Date: 2026-12-13.

Summary: The frontend type-checks with TypeScript 6.0.3 and vue-tsc 3.4.1, because the stable Vue language tools do not support TypeScript 7 yet.
Read this when: you upgrade TypeScript or vue-tsc, or see a suggestion to move to the native TypeScript compiler.

## Context

TypeScript 7 (the native Go port) is released and much faster. Vue single-file components need vue-tsc, whose stable line targets the TypeScript 6 API; TypeScript 7 support exists only in the Vue Language Tools v4 alpha.

## Decision

Pin `typescript` 6.0.3 and `vue-tsc` 3.4.1; `make typecheck` runs `vue-tsc --noEmit`. Revisit when a stable vue-tsc supports TypeScript 7.

## Alternatives considered

TypeScript 7 with the Vue Language Tools alpha was rejected: an alpha type checker in the required CI gate would block agents on tool bugs.

## Consequences

Type checking is slower than it could be. The upgrade is a version bump and a CI run when support lands.

## Sources checked

Microsoft TypeScript blog, TypeScript 7.0 announcement; vuejs/language-tools discussion 6121 (TypeScript 7 support status); npm metadata for typescript and vue-tsc.
