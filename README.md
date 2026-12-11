# Chat TUI

A terminal-native, general-purpose conversational AI client. Chat TUI is a durable conversational workspace, not an autonomous coding agent.

## Direction

- Go and a full-screen modern developer TUI.
- OpenAI first, behind an application-owned provider boundary.
- Independent local conversation history in SQLite.
- Streaming responses and hybrid context management.
- macOS arm64/amd64 and Linux arm64/amd64.

## Development status

M1.1 Bootstrap establishes the Go command, configuration, logging, TUI shell, and CI checks.

M1.2 adds application-owned conversation/message types, transactional SQLite repositories, versioned migrations, and startup recovery of interrupted assistant messages.

The current TUI is still a bootstrap screen. Conversation browsing, application orchestration, and provider access are later M1 slices.

The TUI is intended to start without provider credentials. Once sending is implemented, a missing API key will prevent sending only; it will not block startup or local history browsing.

M1 credentials belong in macOS Keychain or Linux Secret Service where available, with `OPENAI_API_KEY` as the headless fallback. Keys are never stored in TOML or SQLite.

## Validated dependency baseline

The M1 direct dependency versions are pinned in [go.mod](go.mod).

Bootstrap validated the Bubble Tea v2, Bubbles v2, Lip Gloss v2, and Glamour v2 stack together. Persistence uses the pure-Go SQLite driver and Goose SQL migrations to keep target builds CGo-free.

File databases use WAL, foreign keys on every connection, and a 5-second busy timeout.

| Component | Version |
|---|---:|
| Go toolchain | 1.27.5 |
| Bubble Tea | v2.3.0 |
| Bubbles | v2.2.2 |
| Glamour | v2.0.1 |
| Lip Gloss | v2.1.1 |
| OpenAI Go SDK | v4.4.0 |
| modernc SQLite | v1.64.0 |
| Goose migrations | v3.30.2 |
| go-toml | v2.4.3 |

## Configuration

Configuration is optional. The default TOML path is under the platform configuration directory; the data directory follows macOS Application Support and Linux XDG data conventions.

The following environment variables override their corresponding non-secret settings:

- `CHAT_TUI_CONFIG`
- `CHAT_TUI_DATA_DIR`
- `CHAT_TUI_DATABASE_PATH`
- `CHAT_TUI_PROVIDER_ID`
- `CHAT_TUI_MODEL_ID`
- `CHAT_TUI_LOG_LEVEL`

API keys are not configuration fields.

Example `config.toml`:

```toml
provider_id = "openai"
model_id = ""
data_dir = ""
database_path = ""
log_level = "info"
```

Empty paths use platform defaults. The M1 model default remains intentionally unset until the OpenAI integration selects and validates one. `OPENAI_API_KEY` is reserved for credential resolution as a headless fallback; it is not read from TOML.

Run `make help` to see the available build and validation targets.

## Documentation

### Product and architecture

- [Product vision](docs/product/vision.md)
- [Product scope](docs/product/scope.md)
- [Architecture](docs/architecture/overview.md)
- [ADR-001: Modular monolith](docs/decisions/ADR-001-modular-monolith.md)
- [ADR-002: Provider abstraction](docs/decisions/ADR-002-provider-abstraction.md)

### Specifications and delivery

- [Roadmap](docs/delivery/roadmap.md)
- [SPEC-001: First working conversation](docs/specifications/SPEC-001-first-working-conversation.md)

### M1 milestones

- [M1.1: Bootstrap](docs/milestones/M1.1-bootstrap.md)
- [M1.2: Domain and persistence](docs/milestones/M1.2-domain-persistence.md)
- [M1.3: Application orchestration
