# Architecture overview

## Direction
Start with a **modular monolith**: one deployable application with clear internal boundaries. Validate package boundaries against the first end-to-end vertical slice rather than creating speculative layers.

## Logical components
- **TUI:** full-screen interface, navigation, input, rendering, and tool status.
- **Application orchestration:** use cases, provider calls, persistence, context assembly, cancellation.
- **Conversation domain:** conversations, branches, messages, typed parts, attachments, tool activity, citations, summaries.
- **Context manager:** selects profile instructions, recent messages, summaries, pinned/relevant material, and attachments within token budgets.
- **Persistence:** SQLite repositories, migrations, search, backup.
- **Provider adapters:** translate app-owned requests and streamed events.
- **Tool orchestration:** hosted and MCP tools, permissions, execution, audit records.
- **Attachment manager:** validation, hashing, storage, and extraction.

These are responsibilities, not a mandatory one-package-per-box layout.

## Provider boundary
The application owns request, message, capability, and event types. Adapters translate provider APIs. OpenAI is first and the Responses API is the current integration direction. Provider SDK types must not leak into the domain.

Candidate interface, subject to validation:

```go
type Provider interface {
    ID() string
    Capabilities() Capabilities
    Models(ctx context.Context) ([]ModelInfo, error)
    Stream(ctx context.Context, req Request) (EventStream, error)
}
```

Normalize text deltas, tool calls/results, citations, usage, completion, and failure. Preserve useful provider-specific metadata as opaque data. Do not pretend all providers support identical features.

## Persistence and conversation model
SQLite is the initial local store. Model more than a flat string list:
- Conversation and branch lineage.
- Ordered messages with typed parts.
- Attachments stored outside message text.
- Tool calls, results, and citations.
- Summaries independent of original messages.
- Provider response IDs and opaque metadata where needed.

M1 persists only conversations and messages, plus the migration tool's version table. The SQLite repositories are exposed through application-owned repository and unit-of-work interfaces; application/domain code does not depend on SQLite types. Migrations and message/activity updates are transactional. The pure-Go modernc driver enables foreign keys and a 5-second busy timeout on every connection and uses WAL for file databases. Add later tables only with their corresponding feature migrations. Store future attachment bytes outside SQLite using SHA-256 content-addressed paths.

## Context strategy
1. Include standing profile instructions and explicitly selected context.
2. Keep recent messages in full.
3. Use persisted summaries for older portions of long conversations.
4. Include pinned/relevant messages and current attachments when selected.
5. Respect model-specific token budgets.

Summaries are derived artifacts, not replacements for source messages; users can inspect and regenerate them.

## Authentication and privacy
Use a credential-provider abstraction. Initially support API keys stored in macOS Keychain and an appropriate Linux secret service. ChatGPT subscription login must not be assumed to be a general-purpose API credential. Do not copy Codex credentials, scrape private endpoints, or reverse engineer undocumented flows. Investigate only officially supported options; this must not block the MVP. API usage may be billed separately from ChatGPT subscriptions.

Local history is authoritative locally, but provider-side retention is a separate concern. Local persistence does not imply stateless provider requests or disabled provider retention. Never store credentials in SQLite, logs, or exports.

## Tools and permissions
Keep hosted provider tools distinct from local/MCP tools. Calls are visible, associated with the originating message, and recorded with arguments, status, and results.

| Operation | Default |
|---|---|
| Read approved files | Allow |
| Search approved directories | Allow |
| External MCP tools | Ask |
| Write files | Ask |
| Execute shell | Deny |

Define approved path scope and permission UX before enabling tools.

## Attachments
Validate MIME type and size, compute SHA-256, store outside SQLite, and extract text where applicable. Initial targets: PNG, JPEG, WebP, PDF, TXT, Markdown, DOCX, CSV, JSON, and source code. Provider adapters determine how content is transmitted.

## Technology direction
Go; Bubble Tea, Bubbles, Lip Gloss, Glamour; OpenAI Go SDK; SQLite via a pure-Go driver where practical; TOML; MCP Go SDK; `slog`; SQL migrations; SQLite FTS5. The validated M1 direct dependency versions are recorded in `go.mod` and README.

## Platforms and runtime
Targets: macOS arm64 (primary), macOS amd64, Linux amd64, Linux arm64. Maintain one Go module/source tree; use OS-specific code only for integrations. CI cross-compiles all four.

Use macOS Application Support and Linux XDG data directories. Persist the user message before provider submission and assistant output incrementally. Preserve partial output on interruption/cancellation, distinguish error types, and keep the UI responsive during I/O.

## Questions to validate
Provider event-stream interface; schema/migrations; Linux secret-store fallback; terminal rendering fallbacks; capability UX; ChatGPT export import fidelity.
