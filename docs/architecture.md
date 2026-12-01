# Architecture

The CLI and terminal workspace share a module registry. SML owns declarative layout and hit-testing; the host owns mouse input, navigation and dispatch. SCL owns declarative configuration and validation. Neither language may execute shell commands.

## Current development slice

- Native terminal event loop using tcell, embedded SML view, clickable navigation and local runtime doctor.
- Built-in module contract and deterministic registry.
- SCL project validation, bounded configuration values.
- No network access, external executable plugins or vulnerability claims in this slice.

## Next milestones

1. Reproducible dependency lock, cross-platform builds, SML integration tests and terminal compatibility.
2. Job queue with bounded workers, cancellation, deadlines, structured progress, and batched UI updates. Use frame differences and binding invalidation after profiling.
3. Local SQLite project/run storage with migrations, bounded evidence, redaction and atomic writes.
4. Explicit authorized target scope, redirect and destination validation, shared rate limits and connection reuse before adding any live assessment modules.
5. Versioned plugin manifests in SCL, host-owned action allowlist, capability validation, explicit installation/trust and isolation. Do not equate subprocess execution with sandboxing. Keep external execution disabled until these protections exist.
6. SMLCSS themes, focus and tab navigation, scrollable views, command palette, module options and accessible status feedback.
7. Bring in safe, reviewed read-only assessment modules via the common contract, then export structured findings and regression evidence.

## Efficiency principles

One core runtime; no browser, daemon or AI requirement. Compile markup once. Bound all queues and data views. Avoid idle polling. Batch UI updates and persist results incrementally. Reuse scoped HTTP transports when live modules are introduced. Benchmark memory, startup latency and rendering before claiming performance.
