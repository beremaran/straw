# Straw monorepo — wiki

Tribal knowledge for long-running work on `straw-monorepo`. Written as history: every claim is dated and,
where it concerns code, pinned to a commit. Sources (subagent reports, PRs, issue threads) are cited, not copied.

## Overview

- [Repo overview](repo-overview.md) — what Straw is, repo layout, toolchain, release flow.
- [Review 2026-11-27](review-2026-11-27.md) — full read-only review findings: state, strengths, defects.
- [Docs audit 2026-11-28](docs-audit-2026-11-28.md) — full documentation audit: 58-file inventory, persona journeys, defects D1–D14, top-15 gaps.

## Docs onboarding (2026-11)

- [Docs onboarding 2026-11](docs-onboarding.md) — three-persona documentation workstream: user decisions, workstreams, status.

## Sprints

- [Sprint 2026-11: improvements](sprint-2026-11-improvements.md) — workstreams addressing the review's defects, status, merge order.

## Architecture entropy reduction (2026-11)

- [Architecture entropy — progress & task pool](architecture-entropy.md) — the convergence workstream: method, conventions, task pool, rounds log.
- Maps (read-only architecture surveys at baseline `f01f15e`):
  - [Server map](maps/server-map.md) — server/ packages, dependency graph, state ownership, duplicates.
  - [Protocol & bindings map](maps/protocol-map.md) — straw.v1 surface, generation pipeline, enforcement inventory.
  - [SDKs map](maps/sdks-map.md) — sdks/go + sdks/python surface, parity, coupling, pin hygiene.
  - [Toolchain & CI map](maps/toolchain-ci-map.md) — machine-enforced constraints, CI job graph, gaps.

## Triage

- [Triage index](triage/index.md) — tracker access rules, including the label-filter trap, plus standing facts about the triage surface.
- [Triage pass 2026-12-04](triage/2026-12-04.md) — first full pass over the `needs-triage` backlog: 15 issues, six area workers, outcomes and environment findings.

## Decisions

- [2026-11-27 sprint decisions](decisions/2026-11-27-sprint-decisions.md) — delivery mode, branch pruning, wiki location, releases deferred.
