# ADR-0002: Vue 3 single-page app with Tailwind tokens and BEM blocks

Status: Accepted. Date: 2026-12-13.

Summary: The frontend is a Vue 3 single-page app in TypeScript, built by Vite, with TanStack Query for server state, Pinia for the little client state there is, Reka UI for accessible primitives, and Tailwind CSS 4 used only as a token system behind BEM class names.
Read this when: you add a frontend dependency, choose where state lives, or need an accessible primitive such as a dialog or a combobox.

## Context

The owner specified Vue with Tailwind and BEM. The app is small (about fifteen routes), used mostly on a phone, and must work offline for logging (ADR-0007). It needs accessible dialogs, radio groups, a combobox for time zones and a menu, and it reads almost all of its data from the API.

## Decision

Vue 3.5 with `<script setup lang="ts">` and the Composition API; Vite 8 builds it into `internal/web/dist/`. Vue Router 5 in history mode under the runtime base path (06-architecture.md, "Serving the SPA under the base path"). TanStack Query 5 (`@tanstack/vue-query`) owns all server state, including caching and refetching; Pinia 4 holds only client state that is not server data (the outbox status and the active rest timer). Reka UI 2 supplies unstyled, accessible primitives (Dialog, RadioGroup, Combobox, DropdownMenu, Tooltip), which our BEM blocks style. vue-i18n 11 renders every string from the shared translation file. uPlot is not used: the two charts are small hand-written SVG components, which keeps them themeable through CSS variables and testable as markup. Styling follows ADR-0020 (which superseded ADR-0006); the file layout follows ADR-0019.

## Alternatives considered

A component kit with its own styles (Vuetify, PrimeVue, Element Plus) was rejected because its look and its class names would fight the token and BEM rules and add weight. Pinia for server data was rejected because it re-implements caching that TanStack Query provides with less code. A charting library (uPlot, ECharts) was considered for the progress chart; with at most a few hundred points and one series, plain SVG is simpler, accessible and identical in the mockups and the app.

## Consequences

The dependency list stays short and pinned (frontend/CLAUDE.md). Components are thin: data comes from query composables in the `api` segments of entity and page slices (ADR-0019), presentation from each component's own scoped styles. A new primitive need is met by Reka UI before writing one by hand.

## Sources checked

npm registry metadata for vue 3.5.47, vue-router 5.7.1, @tanstack/vue-query 5.108.7, pinia 4.1.0, reka-ui 2.12.0, vue-i18n 11.4.29, vite 8.4.2 (versions current on 2026-12-13).
