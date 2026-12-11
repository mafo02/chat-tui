# Delivery roadmap

Deliver milestones as coherent, testable vertical slices.

## M1: First working conversation
**Outcome:** launch, create a conversation, send a message, receive a streamed response, quit, restart, and resume.

Implementation is specified in [SPEC-001: First working conversation](../specifications/SPEC-001-first-working-conversation.md). It defines the user experience, domain and persistence requirements, provider streaming contract, recovery behaviour, tests, and acceptance criteria.

The implementation sequence in SPEC-001 is the starting plan. Codex may propose adjustments after inspecting the repository, provided material changes are explained.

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
