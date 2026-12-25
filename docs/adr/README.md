# Architecture decision records

Summary: one file per decision that an implementer might otherwise question or undo, numbered in the order the decisions were made. Each states the context, the decision, the alternatives and the consequences, and the sources that were checked.
Read this when: a spec document cites an ADR, or you are about to change something an ADR decided. To change a decision, add a new ADR that supersedes the old one; do not rewrite history.

| ADR | Decision |
| --- | --- |
| [0001](0001-house-style-from-3x-ui.md) | Follow the 3x-ui house style, with recorded departures |
| [0002](0002-vue-with-tailwind-and-bem.md) | Vue 3 single-page app with Tailwind tokens and BEM blocks |
| [0003](0003-pure-go-sqlite.md) | SQLite through the pure-Go modernc driver |
| [0004](0004-hand-written-forward-only-migrations.md) | Hand-written, forward-only SQL migrations with a backup first |
| [0005](0005-time-and-units-storage.md) | Store instants as UTC milliseconds with the IANA zone, and quantities as integers in SI units |
| [0006](0006-styling-with-tailwind-apply-and-bem.md) | Superseded by ADR-0020. Style with BEM blocks composed from Tailwind token utilities, one CSS file per block |
| [0007](0007-offline-outbox-and-pwa.md) | Offline logging through an IndexedDB outbox and an installable PWA |
| [0008](0008-client-generated-ids-and-idempotent-put.md) | Client-generated UUIDv7 ids and idempotent PUT for workout data |
| [0009](0009-eslint-and-prettier-over-oxc.md) | ESLint with eslint-plugin-vue, not oxlint; its Prettier half is superseded by ADR-0021 |
| [0010](0010-authentication.md) | Single-owner authentication: argon2id passwords, server sessions with CSRF, scoped API tokens, a private base path |
| 0011 | Withdrawn before any implementation: it covered the spreadsheet import, which was dropped (assumptions A-01). The number is not reused. |
| [0012](0012-analytics-computed-on-read-with-a-reference-oracle.md) | Compute analytics on read in pure Go, checked against an independent Python reference |
| [0013](0013-forms-with-generated-zod-schemas.md) | Validate forms with the generated Zod schemas, without a form library |
| [0014](0014-typescript-6-with-vue-tsc.md) | Pin TypeScript 6.0 with vue-tsc 3, not TypeScript 7 |
| [0015](0015-one-route-registry.md) | One route registry generates the router, the OpenAPI document and the frontend types |
| [0016](0016-postgresql-deferred.md) | PostgreSQL is deferred to an optional milestone M6 |
| [0017](0017-trunk-based-development-with-squash-merge.md) | Trunk-based development with short branches and squash merge |
| [0018](0018-visual-direction.md) | Superseded by ADR-0023. Visual direction: a high-contrast gym tool with one accent |
| [0019](0019-feature-sliced-design-frontend.md) | Organise the frontend with Feature-Sliced Design; its Steiger check is superseded by ADR-0021 |
| [0020](0020-component-scoped-styles.md) | Keep each component's styles in its own `<style scoped>` block (supersedes 0006) |
| [0021](0021-eslint-as-the-only-frontend-linter.md) | ESLint is the frontend's only linter and formatter: no Prettier, no Steiger (supersedes parts of 0009 and 0019) |
| [0022](0022-black-box-tests-in-tests.md) | Test only what the owner or a client sees, from tests/ |
| [0023](0023-follow-the-dtf-design-system.md) | Follow the DTF design system, measured, with listed deviations (supersedes 0018) |
