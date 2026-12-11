# ADR-003: Enforce single-process ownership of a SQLite database

- **Status:** Accepted
- **Date:** 2026-12-11

## Context

Chat TUI is a local-first, single-user terminal application built as a modular monolith. SQLite is the authoritative store for local conversations and messages.

The application performs startup recovery by finding assistant messages left in the `streaming` state and marking them `interrupted`. This is safe only when the process performing recovery can establish that no other live application process owns those streams.

SQLite safely coordinates concurrent database access, including writers using WAL. However, database-level locking does not coordinate application-level ownership of provider requests or streaming messages.

Without process ownership, a second Chat TUI process could start while the first is streaming. Its startup recovery could incorrectly mark the first process's active assistant message as interrupted. The first process could then continue writing to a message whose persisted lifecycle state no longer reflects reality.

Supporting multiple application processes against one database would require an explicit cross-process coordination protocol, not merely relying on SQLite transactions or WAL.

There is no current product requirement for multiple Chat TUI processes sharing one local database.

## Decision

For M1, enforce **one running Chat TUI process per file-backed database path** using an operating-system advisory file lock.

The lock is an application-lifecycle resource, not a domain or repository concern.

### Lock lifecycle

1. Resolve and normalize the configured database path sufficiently to derive a stable lock-file path for that database.
2. Create the database parent directory with restrictive permissions when needed.
3. Open or create a dedicated lock file associated with the database path, using restrictive file permissions.
4. Acquire an exclusive, non-blocking advisory lock before opening the SQLite database, applying migrations, or running startup recovery.
5. Hold the lock for the lifetime of the application process.
6. If acquisition fails because another process owns the lock, stop startup and show a concise, actionable message explaining that another Chat TUI instance is already using this database.
7. Release the lock during orderly shutdown after application work has stopped and the database has been closed.
8. Rely on the operating system to release the advisory lock when the process exits, including abnormal termination.

The lock file is a stable rendezvous point, not the lock state itself. **Do not delete the lock file on release or attempt to infer ownership from its existence.** The kernel-held advisory lock determines ownership. A PID written for diagnostics, if used, must not be treated as authoritative.

Use a platform-specific implementation for the supported targets: macOS arm64/amd64 and Linux arm64/amd64. Keep platform-specific locking code behind a small infrastructure boundary. Do not expose OS locking primitives through domain entities, repository interfaces, or application business contracts.

The lock applies to file-backed databases. In-memory databases used by tests or ephemeral operation do not need a shared filesystem lock.

### Ordering requirement

The process lock must be acquired before any operation that assumes exclusive database ownership, specifically:

- Opening the SQLite store.
- Applying database migrations.
- Running stale-stream recovery.
- Starting application workers that can mutate persisted conversation state.

If the lock cannot be acquired, none of those operations may run.

### Scope

The constraint is per database path, not globally per machine. Separate Chat TUI processes may run concurrently when they use distinct database files.

The M1 application supports one process per database. Within that process, multiple conversations may be browsed and managed, subject to the separate application rule that at most one generation is active per conversation.

## Alternatives considered

### Allow multiple processes and rely on SQLite/WAL

Rejected. SQLite/WAL coordinates database transactions and file access, but does not establish which process owns a provider stream or prevent one process's startup recovery from changing another process's active message.

### Use a PID file

Rejected as the ownership mechanism. PID files can remain after crashes, and process identifiers can be reused. A PID file may be used for diagnostics, but it cannot replace an OS-managed lock.

### Implement leases, heartbeats, and generation ownership

Deferred. A shared-database design would need durable ownership records, lease expiry, heartbeat renewal, atomic acquisition, and fencing so an expired owner cannot continue writing after another process takes over. That complexity is not justified by current product requirements.

### Use a database row as the process lock

Rejected for M1. It would require lease and crash-recovery semantics and would couple application lifecycle ownership to database initialization, precisely where exclusive ownership is needed before migrations and recovery.

## Consequences

**Benefits**

- Startup recovery can safely treat all persisted `streaming` messages as abandoned by a previous process.
- Prevents two application processes from independently mutating the same conversation database.
- Keeps the M1 concurrency model simple and testable.
- Uses the operating system to release ownership automatically after process termination.
- Preserves SQLite/WAL for normal persistence without introducing a distributed coordination protocol.

**Trade-offs and constraints**

- Users cannot open two Chat TUI instances against the same database simultaneously.
- Applications configured with different database paths remain independent.
- Lock-file path derivation must be stable for equivalent database paths; path aliases and symlinks should be considered to avoid accidental duplicate locks where practical.
- Advisory locks are cooperative. All Chat TUI entry points that access the database must follow this protocol.
- The lock is intended for local filesystems. Shared/network filesystem semantics are not a supported multi-host coordination mechanism.
- Lock acquisition, startup failure, and orderly release must be handled without leaking file descriptors.

## Required verification

Implementation must include tests for:

- Successful acquisition of an unowned database lock.
- Rejection of a second concurrent acquisition for the same database path.
- Successful acquisition after the first owner releases the lock.
- Automatic release after the owning process terminates, verified with a subprocess test.
- Independent acquisition for distinct database paths.
- Startup ordering: no database open, migration, or stale-stream recovery occurs if lock acquisition fails.
- Supported macOS and Linux builds for amd64 and arm64.

The application must report lock contention as a normal startup condition, not as database corruption or an unexplained SQLite error.

## Revisit

Revisit this decision only when there is a concrete requirement for multiple Chat TUI processes, background workers, or other clients to share one database.

A future shared-database design must introduce explicit generation ownership and crash-safe coordination, including leases and fencing or an equivalent mechanism. It must also redefine startup recovery so one process cannot interrupt another process's live work.

Until that decision is made, single-process ownership is a deliberate M1 constraint.
