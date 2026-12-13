# ADR-0008: Client-generated UUIDv7 ids and idempotent PUT for workout data

Status: Accepted. Date: 2026-12-13.

Summary: The client chooses UUIDv7 ids for workouts, workout exercises and sets and creates or replaces them with `PUT /…/{id}`; repeating a request is always safe. The server generates every other id.
Read this when: you add a write endpoint for training data, touch the outbox, or wonder why sets are not created with POST.

## Context

Offline replay (ADR-0007) and ordinary network retries both resend requests whose first attempt may have succeeded. With `POST`, a retry creates a duplicate set; with server ids, the client cannot reference a workout it created offline.

## Decision

Ids are UUIDv7 (time-ordered, so primary-key indexes stay append-mostly), generated in the browser with `crypto.getRandomValues` and in Go by `internal/uuidv7` (wrapping `github.com/google/uuid` v1.6.0). The first `PUT` creates and returns 201; an identical repeat returns 200 and changes nothing; a different body replaces the writable fields and returns 200; an id owned by another user returns 404 (invariant I-15, 04-api.md, "Idempotency"). Exercises, aliases, tokens and import batches are created with `POST` and server ids, because they are not created offline.

## Alternatives considered

`POST` with an `Idempotency-Key` header was rejected: it needs a key store with expiry and still leaves the client unable to reference unsaved parents. UUIDv4 was rejected for index locality. ULIDs were rejected because UUIDv7 is standard (RFC 9562) and fits the `uuid` column type in a later PostgreSQL store.

## Consequences

Every training-data write is replayable. The server validates that a client id is a well-formed UUID (`400 validation_failed` otherwise).

## Sources checked

RFC 9562 (UUID version 7); pkg.go.dev for github.com/google/uuid v1.6.0 (`NewV7`).
