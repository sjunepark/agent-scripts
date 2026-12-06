# Go 1.21-1.24 idioms and gotchas

Released August 2023 to February 2025. Features are assumed known; this file
lists the idioms to prefer when the module's `go` directive allows them and the
behavior changes that still bite. Each idiom raises the minimum to its release.

## Prefer

- `slices`, `maps`, and `cmp` helpers over hand-written loops and sort
  closures; built-in `min`, `max`, and `clear` (1.21).
- `log/slog` for structured logging; `context.AfterFunc`, `WithoutCancel`,
  and `WithDeadlineCause`/`WithTimeoutCause`; `sync.OnceFunc` and
  `OnceValue` (1.21).
- `for i := range n` for counted loops; no `x := x` copies, since loop
  variables are per-iteration once the file's version is 1.22+ (1.22).
- `http.ServeMux` method and wildcard patterns such as `"GET /items/{id}"` with
  `r.PathValue` before reaching for a router (1.22).
- `math/rand/v2` for non-security randomness; `crypto/rand` for secrets (1.22).
- `iter.Seq`/`iter.Seq2` and range-over-func for custom sequences;
  `slices.Collect`, `maps.Keys`, and other iterator helpers (1.23).
- `tool` directives in `go.mod` with `go get -tool` and `go tool`, replacing
  blank-import `tools.go` files (1.24).
- Generic type aliases such as `type Set[T comparable] = map[T]struct{}` (1.24).
- `for b.Loop()` in new benchmarks; `t.Context()` and `t.Chdir()` in tests;
  `os.Root`/`os.OpenRoot` for directory-scoped, traversal-resistant file
  access; `json:",omitzero"` (1.24).

## Gotchas

- The `go` directive is a strict minimum since 1.21. The `toolchain` directive
  and `GOTOOLCHAIN` select the toolchain that builds; they do not lower the
  module's requirement. `GODEBUG` defaults follow the main module's `go` line.
- `panic(nil)` raises `*runtime.PanicNilError` for modules targeting 1.21+.
- Raising a file to 1.22 changes loop-variable sharing; code that relied on
  one shared variable must model it explicitly. New `ServeMux` precedence can
  change escaped or brace-containing patterns.
- Timers for modules targeting 1.23+: channels are unbuffered, `Stop`/`Reset`
  discard stale values, and unreferenced timers are collected. Replace
  `len(t.C)` polling with a nonblocking receive.
- Top-level `math/rand.Seed` is a no-op from 1.24; use a local generator.
- `slices.Delete` and related functions zero the vacated tail (1.22).
- `go vet` flags standard-library symbols newer than the file's version (1.23)
  and nonconstant `fmt.Printf(s)` format strings (1.24).

Official details: [Go release history](https://go.dev/doc/devel/release) and
[Go toolchains](https://go.dev/doc/toolchain).
