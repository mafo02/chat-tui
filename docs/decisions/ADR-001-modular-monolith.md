# ADR-001: Start with a modular monolith

- **Status:** Accepted
- **Date:** 2026-12-11

## Context
Chat TUI is a local, single-user terminal application. Its initial scale does not justify distributed services, while UI, domain, persistence, providers, context, tools, and attachments have distinct responsibilities.

## Decision
Build one deployable application with internal boundaries for the TUI, application orchestration, conversation domain, context management, persistence, provider adapters, tool orchestration, and attachment management. Enforce boundaries through pragmatic package dependencies and app-owned interfaces.

## Consequences
**Benefits:** simple local development, testing, packaging, and distribution; no service operations; modules can evolve independently when boundaries are respected.

**Trade-offs:** package dependency discipline is required; the process shares runtime/failure boundaries; avoid abstractions without demonstrated value.

## Revisit
Only if concrete needs arise for independent deployment, separate scaling, or process isolation.
