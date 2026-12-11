# ADR-002: Keep providers behind an application-owned boundary

- **Status:** Accepted
- **Date:** 2026-12-11

## Context
OpenAI is the first planned provider, but provider choice should not define the conversation domain or persistence model. Providers differ in models, capabilities, streaming events, tools, multimodal input, and usage reporting.

## Decision
Define application-owned request, message, capability, and streaming-event types. Implement provider-specific translation in adapters. OpenAI is first, using the Responses API as the current integration direction. Preserve useful provider metadata opaquely and expose capabilities explicitly. Finalize the Go interface during the first implementation slice.

## Consequences
**Benefits:** provider SDK types stay out of the domain; additional providers can be added; differences remain visible.

**Trade-offs:** normalized types and adapter code must be maintained; a lowest-common-denominator abstraction is harmful; some provider features will not map neatly.

## Revisit
After a complete streaming conversation works with the first provider, and again when adding a second.
