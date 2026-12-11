# Delivery roadmap

Deliver milestones as coherent, testable vertical slices.

## M1: First working conversation
**Outcome:** launch, create a conversation, send a message, receive a streamed response, quit, restart, and resume.

Candidate work:
1. Toolchain, Makefile, repository conventions, and four-platform CI.
2. Domain entities and application interfaces.
3. SQLite repositories and migration runner.
4. Full-screen Bubble Tea shell.
5. OpenAI Responses streaming adapter.
6. Conversation orchestration, cancellation, and incremental persistence.
7. Response rendering and conversation scrolling.

**Definition of done:** create/resume conversations; persist user messages before submission and assistant output incrementally; restore after restart; preserve partial output on failure/cancellation; tests and cross-platform builds pass.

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
