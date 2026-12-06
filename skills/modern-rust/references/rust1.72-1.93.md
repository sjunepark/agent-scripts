# Rust 1.72-1.93 idioms and gotchas

Released August 2023 to January 2026. Prefer these idioms when the declared
MSRV and edition allow them; each sets MSRV to the release noted.

## Prefer

- `LazyLock`/`LazyCell` (1.80) and `OnceLock` over `lazy_static` or
  `once_cell`; `#[expect(lint, reason = "...")]` over `#[allow]` (1.81).
- `c"..."` literals and `offset_of!` (1.77); exclusive range patterns `a..b`
  (1.80); `&raw const`/`&raw mut` over `addr_of!` (1.82); `use<..>` precise
  capturing for `impl Trait` (1.82).
- `async fn` and `-> impl Trait` in traits (1.75), `async` closures with the
  `AsyncFn*` bounds (1.85), and trait-object upcasting (1.86).
- `if let ... && let ...` chains in `if` and `while` (1.88, Edition 2024 only).
- `[expr; _]` const-generic inference in bodies (1.89); `strict_*` integer
  arithmetic when overflow must panic in every profile (1.91).
- Library helpers: `Option::is_none_or`, `iter::repeat_n` (1.82);
  `get_disjoint_mut` (1.86); `Vec::extract_if` (1.87) and `HashMap`/`HashSet`
  `extract_if` (1.88); `std::io::pipe` (1.87).
- `[lints]`/`[workspace.lints]` (1.74), `cargo::KEY=VALUE` build-script output
  (1.77), and `cargo publish --workspace` (1.90).

## Edition 2024 (MSRV 1.85)

- Migrate with `cargo update`, `cargo fix --edition`, then change `edition`;
  review fixes, which skip doctests and generated code. Use 1.85.1+.
- Implies resolver 3 (MSRV-aware selection); virtual workspaces must set
  `resolver = "3"` explicitly. Older editions opt in from 1.84.
- `if let` scrutinee and tail-expression temporaries drop earlier; recheck
  lock and guard lifetimes. RPIT captures all in-scope lifetimes; use `use<>`.
- `extern` blocks need `unsafe extern`; `no_mangle` and `export_name` need
  `#[unsafe(...)]`; `std::env::set_var`/`remove_var` are `unsafe`; references
  to `static mut` are denied; `gen` is reserved; never-type fallback is `!`.

## Gotchas

- Public `async fn` in traits: callers cannot require `Send` and the method is
  not dyn-compatible; adding bounds later is a breaking change.
- Since 1.80 every build checks `cfg` names; declare custom cfgs through
  `unexpected_cfgs` `check-cfg` or `cargo::rustc-check-cfg`.
- Panics crossing `extern "C"` abort (1.81); use a `-unwind` ABI when needed.
  The 1.81 sorts may panic on inconsistent `Ord` or comparators. Removing
  `unsafe` made redundant by newer releases breaks older compilers.
- New warnings break `-D warnings`: `mismatched_lifetime_syntaxes` (1.89).
  Deny-by-default lints break builds outright: `dangerous_implicit_autorefs`
  (1.89), trailing-semicolon macro expansions (1.91), never-type fallback
  (1.92).
- `rust-lld` is the default linker on `x86_64-unknown-linux-gnu` (1.90); opt
  out with `-C linker-features=-lld`. Musl targets use musl 1.2.5 (1.93);
  require `libc` 0.2.146+. `wasm32-wasi` is `wasm32-wasip1` since 1.84.
- `time` older than 0.3.35 fails type inference on 1.80+; 1.77.2 and 1.81 fix
  Windows batch-file argument escaping, so do not pin older patches.

Official details: [Rust release notes](https://doc.rust-lang.org/stable/releases.html).
