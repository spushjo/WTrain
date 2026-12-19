# ADR-0017: Trunk-based development with short branches and squash merge

Status: Accepted. Date: 2026-12-13.

Summary: All work lands on `main` through short-lived branches, one vertical slice per pull request, squash-merged with a Conventional Commit title; `main` is always releasable.
Read this when: you open a branch or pull request, or plan how to split a feature.

## Context

Agents implement one feature per session (.github/claude/SESSION_PROMPT.md). Long-lived branches would make agents merge each other's half-finished work.

## Decision

Branches are named `feat/F-017-log-sets`, `fix/<topic>` and so on, live at most a few days, and are rebased on `main` before review. A pull request is one feature or one fix with red and green evidence (08-git-and-ci.md, "Pull requests"). Merges are squash merges whose title is a Conventional Commit; `main` requires the `verify` check, a linear history, and no force pushes. Releases are tags on `main`.

## Alternatives considered

Git flow (develop and release branches) was rejected as ceremony for one product with continuous delivery. Merge commits were rejected because a slice's intermediate commits are not individually green.

## Consequences

The changelog is generated from squash titles. Reverting a feature is one `git revert`.
