---
name: modern-go
description: "Modern Go release awareness for any Go source, test, module, tooling, build, upgrade, or API work from Go 1.21 onward."
---

# Modern Go

Anchor Go work in the repository's declared version, not the model's training
cutoff.

## Orient

1. Inspect the `go` and optional `toolchain` directives in `go.mod`, plus
   `go.work`, CI, container, and local toolchain pins when relevant.
2. Separate the module's minimum language/toolchain requirement from the
   toolchain selected to run the build. Use newer features only when the
   declared compatibility target permits them or the task raises that target.
3. Read the notes for features and behavior the task depends on. For an
   upgrade, check intervening releases for changes to the supported targets,
   toolchain, runtime defaults and APIs in use. Follow the full sequence only
   when compatibility depends on it.

## Release Radar

- [Go 1.21-1.24](references/go1.21-1.24.md) — idioms to prefer (generic
  collection helpers, `slog`, integer and function ranges, `ServeMux` patterns,
  `go.mod` tools) plus toolchain, loop-variable, and timer gotchas.
- [Go 1.25](references/go1.25.md) — container-aware `GOMAXPROCS`,
  `WaitGroup.Go`, stable `synctest`, and experimental JSON v2.
- [Go 1.26](references/go1.26.md) — `new(expr)`, modernized `go fix`, Green Tea
  GC by default, and test artifacts.
- [Go 1.27](references/go1.27.md) — generic methods, stable JSON v2, ML-DSA,
  and removed `GODEBUG` settings.

Coverage ends at Go 1.27. For a newer or uncertain toolchain, consult the
current official release history and release notes before making
version-sensitive decisions. Use the bundled files as orientation, then verify
exact APIs and behavior in current official documentation.
