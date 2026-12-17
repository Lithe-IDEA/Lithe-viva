# C ABI frame benchmarks (issue #107)

Reproducible per-frame benchmarks for the experimental C ABI in `capi/`. One
scene is declared three ways and measured with and without `ui.MemoOn`:

- **go** — the list declared as plain Go controls.
- **purego** — the same list declared by a C plugin (`testdata/viva_bench.c`)
  mounted on the default purego backend (one process-level callback).
- **cgo** — the same C plugin on the `-tags capi_cgo` backend (one exported
  trampoline).

## Scene

One page, 520×420 logical pixels. The host view is a padded column holding a
`Go tick: N` text (so the host repaints every frame) and the list:

- 333 rows, each row a `Row` with two texts and one button:
  `Row N: item`, `Detail N: tick T`, `Mark done N`.

The C plugin (`testdata/viva_bench.c`) declares the same 333 rows, texts and
buttons through `viva.h` only. The Go variant uses `ui.KeyInt` row keys and the
same labels.

Two modes:

- **static** — the list content does not change between frames. With Memo on,
  the list/slot is declared once and every later frame hits the cache.
- **update** — the tick in the second text changes every frame; the C slot's
  revision is bumped (`Instance.Invalidate`) so Memo misses and redeclares.

`TestBenchSceneParity` checks the Go and C declarations produce the same 999
labels; `TestBenchMemoSkipsStaticScene` checks the memo variants really skip
static redeclaration.

## Machine and commands

- Machine: Apple M4 (10 cores), 24 GiB RAM, macOS 27.4, Darwin 27.4.0 arm64,
  `go1.27.4 darwin/arm64`.
- Other work was running on the machine during the runs, so wall times are
  noisy; every group was run with `-count=5` and the median is reported.
  Allocation counts are stable across runs.

```sh
GOFLAGS=-p=2 go test -run '^$' -bench '^BenchmarkFrame$' -benchmem -count=5 ./capi/
GOFLAGS=-p=2 go test -run '^$' -bench '^BenchmarkFrame$' -benchmem -count=5 -tags capi_cgo ./capi/
```

`op` is one painted frame (`ns/op` converted to µs, `B/op` and `allocs/op` are
per frame).

## Baseline (before purego allocation work)

### Default build (purego backend)

| Mode | Variant | µs/frame (median) | B/frame | allocs/frame |
|---|---|---:|---:|---:|
| static | go | 465.7 | 20477 | 1234 |
| static | go-memo | 143.8 | 23 | 1 |
| static | purego | 1580.5 | 190264 | 5757 |
| static | purego-memo | 153.5 | 23 | 1 |
| update | go | 974.8 | 22653 | 1497 |
| update | go-memo | 1028.4 | 22626 | 1494 |
| update | purego | 1587.4 | 190366 | 5758 |
| update | purego-memo | 2977.3 | 190364 | 5757 |

### `-tags capi_cgo` build (cgo backend)

| Mode | Variant | µs/frame (median) | B/frame | allocs/frame |
|---|---|---:|---:|---:|
| static | go | 872.7 | 20477 | 1234 |
| static | go-memo | 192.2 | 23 | 1 |
| static | cgo | 1522.4 | 19506 | 1422 |
| static | cgo-memo | 188.7 | 23 | 1 |
| update | go | 1230.3 | 22527 | 1481 |
| update | go-memo | 1356.8 | 22404 | 1466 |
| update | cgo | 2252.5 | 19609 | 1423 |
| update | cgo-memo | 2572.8 | 19609 | 1423 |

Observations:

- Static memo hits cost about 20–25 bytes and 1 allocation per frame (the
  host's `Go tick` text) and skip the whole 333-row declaration.
- The default purego backend allocates about 190 KB/frame (5757 allocs) against
  about 19.5 KB/frame (1422 allocs) for cgo on the same plugin and scene. The
  gap is the per-callback reflect path inside purego (see below).
- Update mode makes Memo miss every frame, so `-memo` is slower than the
  non-memo variant in both backends (the slot's Memo bookkeeping adds work
  without ever skipping a declaration).
