# ADR-0010: Single-owner authentication: argon2id passwords, server sessions with CSRF, scoped API tokens, a private base path

Status: Accepted. Date: 2026-12-13.

Summary: The owner logs in with a password hashed with argon2id; the browser holds an opaque session cookie with a CSRF token for writes; scripts use scoped bearer tokens; the installer puts the app under a random base path.
Read this when: you touch login, sessions, tokens, scopes, CSRF, password storage or the base path.

## Context

WTrain runs on the owner's server, often on the public internet behind a reverse proxy. There is one user (A-03). The owner also wants to script against the API without sharing the password.

## Decision

Passwords: argon2id via `golang.org/x/crypto/argon2` v0.61.0 with memory 64 MiB, iterations 3, parallelism 2, 16-byte salt, 32-byte key, stored as a PHC string; the first password is generated (20 characters from `crypto/rand`) and must be changed at first login. Sessions: a 32-byte random cookie `wtrain_session` (HttpOnly, SameSite=Strict, Path = base path, Secure under TLS), stored only as its SHA-256, 30 days sliding; each session has a `csrf_token` required in `X-CSRF-Token` on every non-GET request. Tokens: `wtr_` plus 43 base64url characters, stored as SHA-256 with an 8-character prefix for display, with scopes `read`, `write`, `admin`; password and session management refuse tokens (`session_required`). Login throttling: 5 failures per username or IP per 15 minutes. The installer generates a random 8-character base path, so the app is not discoverable at `/`. Details: 04-api.md, "Authentication and scopes", and 06-architecture.md, "Authentication and security".

## Alternatives considered

JWTs were rejected: they cannot be revoked without a server list, which makes them sessions with extra steps. OAuth or an external identity provider was rejected as heavy for one user; a reverse proxy can add it. bcrypt was rejected in favour of argon2id's memory hardness.

## Consequences

A lost phone is cut off by revoking its session. A leaked read token cannot change data or lock the owner out. Adding users later needs a users screen, not a redesign (A-03).

## Sources checked

OWASP Password Storage Cheat Sheet (argon2id parameters); pkg.go.dev for golang.org/x/crypto/argon2.
