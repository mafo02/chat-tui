# Repository guidance

- Read relevant product, architecture, and decision documents before changing behaviour or structure.
- Treat this repository as the canonical source of truth; update docs when accepted decisions change.
- Prefer small, coherent vertical slices over broad speculative scaffolding.
- Keep provider-specific types inside adapters. The domain and application layers own their contracts.
- Do not silently override accepted decisions. Explain evidence and propose an ADR update.
- Add or update tests, format code, and run relevant test/build checks.
- Never commit credentials, tokens, private conversation data, or secret-bearing local config.
- Ask before destructive migrations, broad permission changes, or sending local data to external services.
- Avoid CGO where practical.
- Mark plans as plans and implemented behaviour as implemented.
- Report changes, tests, and known limitations.

## Platform targets
- macOS arm64 (primary development target)
- macOS amd64
- Linux arm64
- Linux amd64
