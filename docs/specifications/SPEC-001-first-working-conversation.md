# SPEC-001: First working conversation

- **Status:** Ready for implementation
- **Milestone:** M1
- **Version:** 1.1
- **Date:** 2026-12-11

## 1. Purpose

Deliver the first complete, useful vertical slice of Chat TUI: a user can launch the full-screen terminal application, create or resume a conversation, send a text message to OpenAI, watch the response stream, exit, relaunch, and continue the same conversation.

This specification is intentionally limited to the first text-only conversation loop. It establishes durable domain, provider, persistence, and TUI boundaries without implementing the future roadmap prematurely.

## 2. Scope

### In scope

- Go application entry point and configuration loading.
- Full-screen terminal UI using the Bubble Tea ecosystem.
- Local SQLite database and migrations.
- Create, list, open, and resume conversations.
- Text-only user and assistant messages.
- OpenAI Responses API integration through an application-owned provider interface.
- Streaming text output.
- Cancellation and graceful shutdown.
- Durable persistence of user messages and assistant output, including partial output.
- Useful errors for missing credentials, network failures, API errors, and interrupted responses.
- Unit and integration tests plus cross-compilation for all supported targets.

### Explicitly out of scope

- ChatGPT subscription OAuth or reuse of Codex authentication.
- Additional model providers.
- Tool calling, MCP, shell execution, and file operations.
- Attachments, images, audio, and image generation.
- Web search or hosted tools.
- Conversation branching, profiles, tags, full-text search, and import/export.
- Automatic summarisation or hybrid context compaction.
- Multi-user or remote synchronization.

Do not create placeholder implementations for these features merely to make the architecture appear complete.

## 3. User experience

### 3.1 First launch

1. Load configuration and resolve the application data directory using platform conventions.
2. Create the data directory with owner-only permissions where supported.
3. Open or create the SQLite database and apply pending migrations.
4. Start the full-screen TUI regardless of whether provider credentials are available.

Credential lookup is deferred until the user attempts to send a message. Missing credentials must not prevent startup, browsing existing conversations, or reading history. When sending is attempted without a credential, show actionable setup guidance and keep the conversation intact. Never display a blank screen or panic.

### 3.2 Main screen

Use a restrained, modern developer-TUI visual language. Prioritise legibility, keyboard operation, and useful information density over decoration.

The initial screen contains:

- A compact header with application name, current conversation title, and model.
- A scrollable conversation transcript.
- A message composer anchored at the bottom.
- A compact status area for connection/streaming state, errors, and key hints.

The first version may use a single conversation-focused screen. A full-time multi-pane sidebar is not required. Provide a lightweight conversation picker/list that can be opened on demand.

Messages must be visually distinguishable by role. Assistant output should support readable Markdown rendering where practical, but raw text must remain readable if advanced rendering is unavailable.

### 3.3 Keyboard interaction

Provide and document a consistent initial key map. Exact component bindings may be selected during implementation, but required behaviour is:

| Action | Required behaviour |
|---|---|
| Enter | Submit a non-empty composer message when not streaming |
| Ctrl+J | Insert a newline in the composer |
| Up / Down | Move within a multi-line composer; otherwise follow documented navigation behaviour |
| Page Up / Page Down | Scroll transcript |
| Esc | Cancel the active response; otherwise close an open picker or transient view |
| Ctrl+C | Gracefully exit, flushing pending persistence |
| Conversation picker | Open a list of existing conversations and allow selection |
| New conversation | Create a new empty conversation |

Choose actual shortcut keys for picker and new conversation, document them in UI help/status hints, and avoid conflicts with terminal conventions. Do not silently overload a key in different focus contexts.

While a response is streaming, the composer must not submit another message. It may remain editable, but the UI must clearly communicate that generation is active. Queueing multiple user turns is not required.

### 3.4 Conversation creation and naming

- A new conversation is created when the user explicitly starts one or submits the first message from the initial empty state.
- The initial title may be a deterministic placeholder such as "New conversation".
- After the first user message, generate a simple local title from its first line, trimmed and length-limited. No additional model call is allowed for title generation in M1.
- The user can distinguish the active conversation from others in the picker.
- Selecting an existing conversation loads its messages in stable chronological order.

### 3.5 Empty and loading states

- Empty database: show a welcoming empty state and a clear composer.
- Existing database: resume the most recently active conversation, or show the conversation picker if no active conversation is recorded.
- Loading history: show a non-blocking loading state if retrieval is not immediate.
- Streaming: show an unobtrusive active-generation indicator.
- Failure: show an actionable error without replacing or deleting the user's message.

## 4. Conversation lifecycle

A normal turn follows this sequence:

1. Validate that the composer contains non-whitespace text.
2. Create the conversation if required.
3. Persist the user message and commit the transaction.
4. Create and persist an assistant message with status streaming.
5. Build the provider request from the conversation's supported M1 context.
6. Start the provider stream asynchronously.
7. For each text delta, update the visible transcript immediately and append the delta to pending assistant content.
8. Periodically persist accumulated assistant content without blocking the UI event loop.
9. On successful completion, flush all pending content and mark the assistant message completed.
10. On cancellation, flush pending content and mark the assistant message cancelled.
11. On provider/network failure, flush pending content and mark the assistant message failed, retaining partial text and a safe error description.
12. Allow the user to continue the same conversation.

The user message must be committed before any network request begins. A provider failure must never cause the user message to disappear.

### 4.1 Persistence cadence

Do not issue a SQLite write for every token or delta.

- Update the in-memory UI for each received text delta.
- Persist accumulated assistant text at a bounded interval, suggested default 250 ms, and at sensible size boundaries.
- Always flush before marking a turn terminal: completed, cancelled, or failed.
- If the process is forcibly terminated, at most the unflushed interval of assistant text may be lost.
- On next startup, any message left in streaming state must be reconciled to interrupted without deleting partial content.

The persistence interval should be configurable internally for tests; a user-facing setting is not required in M1.

## 5. Domain model

Define application-owned domain types. Avoid using SQLite rows or OpenAI SDK types as domain entities.

### Conversation

- Stable ID (UUID or equivalent).
- Title.
- Created and updated timestamps.
- Last activity timestamp or equivalent ordering field.
- Provider ID and model identifier used for the conversation, where applicable.

### Message

- Stable ID.
- Conversation ID.
- Monotonic sequence/order within the conversation.
- Role: user or assistant.
- Text content for M1.
- Status: `completed` for user messages; `streaming`, `completed`, `cancelled`, `failed`, or `interrupted` for assistant messages.
- Created and updated timestamps.
- Optional provider response ID and safe error metadata.

Keep the model extensible for future typed message parts, tool activity, citations, and attachments, but do not implement those entities in this milestone unless required by actual provider response handling.

### Invariants

- A message belongs to exactly one conversation.
- Message order is stable and deterministic.
- User messages are immutable after submission in M1.
- Assistant partial content is retained when a turn is cancelled, fails, or is interrupted.
- A conversation's updated/last-activity timestamp changes when a message is added or updated.
- Provider identifiers are metadata, not primary domain identifiers.
- Preserve original messages as the source of truth.

## 5.1 M1 context handling

- Send the entire conversation history in chronological order with each new user turn.
- Do not summarize, automatically truncate, or compact context in M1.
- Preserve original messages unchanged.
- If the provider rejects the request because the context exceeds its window, retain the user message, show an actionable context-window error, and mark the assistant message `failed`. Do not silently drop history or retry with altered context.

## 6. Persistence

Use SQLite with versioned SQL migrations.

Minimum logical tables:

### conversations

- id primary key
- title
- provider_id
- model_id
- created_at
- updated_at
- last_activity_at

### messages

- id primary key
- conversation_id foreign key to conversations
- sequence
- role
- content
- status
- provider_response_id nullable
- error_code nullable
- created_at
- updated_at

Constraints and behaviour:

- Foreign keys enabled on every connection.
- Unique constraint on (conversation_id, sequence).
- Index messages by (conversation_id, sequence).
- Use transactions for conversation/message creation and state transitions where multiple rows are affected.
- Apply migrations at startup; migration failure is fatal and clearly reported.
- Use UTC timestamps in a consistent representation.
- Use parameterised SQL only.
- Evaluate WAL mode and a sensible busy timeout for the selected SQLite driver.
- Do not store API credentials in the database.
- Database access must be behind repository interfaces; TUI components must not issue SQL.

The schema is intentionally minimal. Add future tables through migrations when their feature is implemented, not speculatively.

## 7. Provider integration

### 7.1 Provider-neutral contract

The application layer defines request and event types. The OpenAI adapter translates those to and from the Responses API and its Go SDK.

The contract must support:

- Provider identity and declared capabilities.
- A request containing model ID, system/developer instructions if present, ordered conversation input, and cancellation context.
- A stream of typed events.
- Text delta events.
- Completed event with provider response ID and usage metadata where available.
- Provider error events or returned errors.
- Context cancellation.

Avoid exposing OpenAI SDK event structs outside the OpenAI adapter package.

### 7.2 Streaming semantics

- Use the official OpenAI Go SDK and documented Responses API.
- Stream text deltas as they arrive.
- Treat the provider's terminal completed event as successful completion.
- Treat stream closure without a successful terminal event as an incomplete response, not success.
- Preserve partial content on all abnormal exits.
- Propagate context cancellation to the HTTP request.
- Do not log prompts, full responses, API keys, or sensitive headers by default.
- Keep provider response IDs and usage data as optional metadata.

### 7.3 Model selection

- Model ID must be configurable.
- Do not hard-code a model name throughout the application.
- Provide a documented default that is valid for the selected SDK/API at implementation time, or require explicit configuration if a safe default cannot be established.
- The model shown in the UI must match the model used in the request.

### 7.4 Authentication

M1 supports an OpenAI API key only.

Credential resolution order:

1. macOS Keychain on macOS, or Secret Service on Linux when available and configured.
2. Environment variable `OPENAI_API_KEY` as the fallback, including headless environments where a platform secret service is unavailable.

If no credential is found, sending is blocked with clear setup guidance; startup and history browsing remain available. Never persist credentials in TOML, SQLite, logs, or exported conversation data. The exact credential-store libraries and behavior when Linux Secret Service is unavailable remain implementation choices to validate.

ChatGPT OAuth is not part of M1. Do not read or reuse Codex's local authentication files or call undocumented endpoints.

## 8. Application orchestration and concurrency

- The TUI must remain responsive during provider requests and database work.
- Provider streaming runs outside the Bubble Tea update loop.
- Convert provider events into application events/messages consumed by the TUI.
- Use a context per generation so Esc can cancel the active request.
- Ensure only one generation is active per conversation in M1.
- Serialize or otherwise safely coordinate persistence updates for a streaming assistant message.
- On exit, cancel active generation, wait for the worker to stop within a bounded grace period, and flush pending content.
- Avoid goroutine leaks and sends to closed channels.

Keep orchestration independent of Bubble Tea types. The TUI invokes application use cases and renders their results.

## 9. Configuration

Support a small TOML configuration file with documented defaults.

Minimum settings:

- Default provider ID (initially OpenAI).
- Default model ID.
- Database path override.
- Data directory override, if needed.
- Assistant persistence flush interval for tests/internal tuning (may remain non-user-facing).
- Optional log level.

Environment variables should override corresponding non-secret configuration values where appropriate. API keys are resolved through the credential mechanism described above, not stored in TOML.

The app must work with defaults on macOS and Linux without requiring the user to manually create directories.

## 10. Error handling and recovery

Handle at least:

- Missing API key.
- Invalid API key / unauthorized response.
- Rate limit response.
- Provider validation error.
- Network unavailable / timeout.
- Stream interrupted before completion.
- User cancellation.
- SQLite open, migration, read, and write errors.
- Corrupt or incompatible database.

User-facing messages should be concise and actionable. Detailed diagnostics may be logged without secrets or full conversation content.

A failed request remains visible in history with its user message and any assistant partial output. Do not automatically retry a generation in M1, because retrying may duplicate provider charges or produce ambiguous conversation state.

## 11. Logging and diagnostics

Use structured logging (standard slog is the current direction).

- Logs go to stderr or an application log file, not into the rendered transcript.
- Include useful operation identifiers and error categories.
- Redact credentials and authorization headers.
- Do not log full prompts, message bodies, or provider response bodies by default.
- The UI should not be polluted by routine diagnostic output.

## 12. Testing strategy

### Domain and application unit tests

- Conversation and message invariants.
- Empty/whitespace input rejection.
- Correct message ordering.
- Successful, cancelled, failed, and interrupted generation state transitions.
- Persistence flush behaviour and partial content retention.
- Provider stream closure without a completed event is treated as incomplete.

### Persistence tests

- Migrations from an empty database.
- Foreign-key enforcement.
- Conversation creation and retrieval.
- Message ordering and status transitions.
- Transaction rollback on failure.
- Reopening the database preserves the full conversation.
- Startup reconciliation changes stale streaming messages to interrupted.

### Provider adapter tests

- Use an HTTP test server or SDK-supported test seam; do not make real API calls in unit tests.
- Text deltas map to application events in order.
- Completed event captures response metadata.
- Provider errors map to safe application errors.
- Context cancellation terminates the stream.
- Unexpected stream closure is detected.

### TUI tests

- Initial empty state.
- Composer input and submission.
- Streaming indicator and incremental text rendering.
- Esc cancellation.
- Conversation picker selection.
- Graceful quit behaviour.

### End-to-end/manual verification

With a valid API key:

1. Start with an empty data directory.
2. Create a conversation and submit a message.
3. Observe streamed output.
4. Exit normally.
5. Restart and verify both messages and the final response are present.
6. Start another response and cancel it; verify partial output remains.
7. Simulate or induce a provider failure; verify the user message remains and the failure is visible.

No tests should require a live API key in CI.

## 13. Build and platform requirements

One Go module and source tree must build for:

- macOS arm64 (primary development target).
- macOS amd64.
- Linux arm64.
- Linux amd64.

Prefer a pure-Go SQLite driver to avoid CGO and simplify cross-compilation. Validate the selected Go version against the actual Go toolchain available on the developer machine and CI; do not assume a future or unavailable toolchain.

Required checks:

- gofmt on all Go files.
- go test ./...
- go vet ./....
- Cross-compilation for all four targets.
- No secrets in committed files.

## 14. Suggested implementation sequence

Codex should inspect the repository and propose a concise plan before making broad changes. Implement in small vertical increments:

1. **Bootstrap:** Go module, command entry point, configuration, logging, Makefile, CI matrix.
2. **Domain:** conversation/message types, statuses, validation, unit tests.
3. **Persistence:** SQLite connection, migration runner, repositories, persistence tests.
4. **Application use case:** create/list/open conversation and implement submit-turn, stream-event orchestration, and cancellation against a deterministic fake provider; test success and abnormal stream outcomes.
5. **Provider:** OpenAI Responses adapter and adapter tests; replace the fake provider only after the application contract and orchestration are covered.
6. **TUI shell:** full-screen layout, composer, transcript, empty/loading/error states.
7. **Integration:** connect TUI to application use cases, incremental rendering and persistence.
8. **Recovery and polish:** interrupted stream reconciliation, graceful shutdown, keyboard help, platform builds.

Codex may adjust ordering if repository evidence justifies it, but should explain material changes.

## 15. Acceptance criteria

M1 is complete only when all of the following are true:

- [ ] Application launches in a full-screen terminal UI on macOS arm64.
- [ ] Application creates its data directory and SQLite database automatically.
- [ ] Application starts and existing conversations remain browsable when no OpenAI API key is configured.
- [ ] Attempting to send without credentials shows actionable configuration guidance without losing the user message.
- [ ] User can create a conversation and submit a non-empty text message.
- [ ] User message is committed before the provider request starts.
- [ ] OpenAI response text appears incrementally while streaming.
- [ ] Assistant content is periodically persisted and finally flushed.
- [ ] Successful responses are marked completed.
- [ ] Cancellation preserves partial content and marks the assistant message cancelled.
- [ ] Provider failure preserves the user message and any partial assistant output.
- [ ] Relaunch restores conversations and their messages in correct order.
- [ ] Each request includes the full chronological conversation history; no automatic summarization, truncation, or compaction occurs in M1.
- [ ] Context-window errors are shown explicitly and do not cause history to be discarded or altered.
- [ ] Stale streaming messages are reconciled as interrupted on startup.
- [ ] UI remains responsive while streaming.
- [ ] Credentials and conversation contents are not leaked into logs.
- [ ] Automated tests pass without live API credentials.
- [ ] Cross-compilation succeeds for macOS arm64/amd64 and Linux arm64/amd64.
- [ ] README and configuration documentation explain setup and key bindings.

## 16. Open implementation choices

These are intentionally delegated to implementation investigation, provided the requirements above are met:

- Exact Keychain and Linux Secret Service libraries and behavior when the secret service is unavailable.
- Exact model default.
- Exact conversation picker and new-conversation shortcuts.
- Exact Markdown rendering strategy and fallback.
- Exact persistence flush size threshold in addition to the 250 ms target.

Any decision that materially changes product behaviour or accepted architecture should be brought back for review and recorded in an ADR when appropriate.

## 17. Approved implementation refinements

- Implement a deterministic fake provider and application orchestration before integrating the OpenAI provider.
- Keep the TUI independent of provider SDK types and packages.
- Use one shared Go module and source tree; avoid CGo where practical.
- Validate the Go toolchain and dependency versions together, confirm Bubble Tea v2 compatibility across the Charm components, and record exact validated pins in `go.mod` and project documentation.
- Bootstrap validation pins Go 1.27.5, Bubble Tea v2.3.0, Bubbles v2.2.2, Glamour v2.0.1, Lip Gloss v2.1.1, OpenAI Go SDK v4.4.0, modernc SQLite v1.64.0, Goose v3.30.2, and go-toml v2.4.3. The same direct versions are recorded in `go.mod` and README.
- The optional configuration file is `config.toml` in the platform configuration directory; `CHAT_TUI_CONFIG` can override its path. Configuration keys and environment overrides are documented in README.
- Implement in small, testable increments. Run tests and cross-compilation before declaring M1 complete.
- Do not implement speculative future functionality or placeholder packages for out-of-scope features.
