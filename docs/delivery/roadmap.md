# Delivery roadmap

Deliver milestones as coherent, testable vertical slices. M1 milestone specifications are created together so implementation can proceed one slice at a time while the next slices remain visible and reviewable.

## M1: First working conversation

**Outcome:** launch, create a conversation, send a message, receive a streamed response, quit, restart, and resume.

[ SPEC-001: First working conversation ](../specifications/SPEC-001-first-working-conversation.md) defines the product-level M1 requirements and overall acceptance criteria.

### M1 implementation slices

| Milestone | Scope | Status |
|---|---|---|
| [M1.1 Bootstrap](../milestones/M1.1-bootstrap.md) | Go application foundation, configuration, logging, TUI shell, CI | Completed |
| [M1.2 Domain and persistence](../milestones/M1.2-domain-persistence.md) | Conversation/message model, SQLite schema, repositories, recovery | In progress |
| [M1.3 Application orchestration](../milestones/M1.3-application-orchestration.md) | Application use cases, provider contract, fake provider, streaming lifecycle | Planned |
| [M1.4 OpenAI integration](../milestones/M1.4-openai-integration.md) | Responses API adapter, credentials, errors, live API smoke test | Planned |
| [M1.5 TUI integration](../milestones/M1.5-tui-integration.md) | Conversation UX, composer, transcript, streaming and cancellation | Planned |

The milestone documents are planning baselines, not permission to implement all slices simultaneously. Finish and review each slice before steering Codex to the next. If implementation evidence requires a change, explain it and update the relevant document.

**M1 definition of done:** create/resume conversations; persist user messages before submission and assistant output incrementally; restore after restart; preserve partial output on failure/cancellation; tests and cross-platform builds pass.

## M2: History and context
Conversation navigation/search, profiles, hybrid context, inspectable summaries, ChatGPT export import with branch relationships where possible, JSON/Markdown export, backup/restore, branching.

## M3: Multimodal
Attachment storage, image/document input, text extraction, provider-specific representation, terminal image display with file-path fallback.

## M4: Research and tools
Hosted web research, tool event model, MCP client, explicit permissions, auditable calls/results, approved file reading and directory search.

## M5: Product polish
Keyboard UX, Markdown/tables/code/LaTeX, configuration/model selection, terminal compatibility, diagnostics and recovery.

## M6: Additional provider
Choose a second provider based on user need, validate the abstraction against real differences, and refine capability negotiation.

## Delivery discipline
Keep tasks reviewable. Agree expected behaviour before implementation. Have Codex inspect and plan before substantial changes. Update docs/ADRs when decisions change. Validate dependency versions rather than copying assumptions from design notes.
