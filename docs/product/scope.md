# Product scope

This document describes intended scope, not features already implemented.

## First usable release
- Full-screen terminal interface.
- Create and name conversations.
- Send messages to OpenAI and stream responses.
- Persist user and assistant messages locally.
- Resume conversations after restart.
- Navigate and read history.
- Handle cancellation, interruption, and provider errors without losing received content.

## Planned capabilities
- Conversation list, search, tags, and profiles.
- Model selection and provider-supported reasoning controls.
- Hybrid context management and persisted summaries.
- Conversation branching.
- Markdown, tables, code highlighting, and LaTeX where terminal support permits.
- Image and document attachments.
- Web research and selected hosted tools.
- MCP integrations with explicit permissions.
- ChatGPT export import; JSON/Markdown export; backup and restore.
- Image generation as a later capability, with terminal display fallbacks.

## Initial non-goals
- Autonomous coding-agent behaviour or automatic repository modification.
- Local model inference.
- Browser UI, voice, or multi-user collaboration.
- Replicating every ChatGPT feature.

## Boundaries
- Local history is authoritative for this application.
- External transmission must be an explicit, understandable part of a user action.
- Tool calls and results are associated with the originating conversation and recorded.
- File writes require confirmation; shell execution is denied by default.
- Credentials belong in platform secret stores, never plaintext config or the conversation database.

## Open questions
Officially supported third-party ChatGPT authentication, terminal image protocols, capability presentation, and attachment limits require investigation. The MVP must not depend on undocumented or reverse-engineered authentication.
