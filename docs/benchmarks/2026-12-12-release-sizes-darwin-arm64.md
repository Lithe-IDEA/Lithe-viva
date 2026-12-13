# Release sizes of the example applications

Measured 2026-12-12 on Apple M2 Pro, macOS 15.5, Go 1.26.0, at `087d332d` in a
clean checkout. Method: `benchmarks/size.sh`, which builds through `viva build`
(`-trimpath`, stripped link, fixed build ID, the macOS deployment target and the
Windows GUI subsystem). Windows and Linux programs were cross-built from the
same macOS host and were not run.

| Program | Target | Bytes | MiB |
| --- | --- | ---: | ---: |
| `examples/guides/hello` | darwin/arm64 | 5,992,546 bytes | 5.71 |
| `examples/guides/hello` | windows/amd64 | 6,504,448 bytes | 6.20 |
| `examples/guides/hello` | linux/amd64 | 6,889,701 bytes | 6.57 |
| `cmd/showcase` | darwin/arm64 | 10,076,706 bytes | 9.61 |
| `cmd/showcase` | windows/amd64 | 11,217,920 bytes | 10.70 |

`hello` is one `ui` page with one button; `showcase` is the native component
gallery with every component and preview linked in. Both are above the 4 MiB
budget the performance guide sets for a minimal application, and the showcase is
above its 8 MiB review line. The hello figures were identical across four runs
on this date; the showcase figure moves with every component commit, so it is
only comparable at the same commit.

## What this replaces

The home page quoted 1,697,506 bytes (1.6 MiB) from the M0 report
(`m0-darwin-arm64.md`, 2026-10-12): a minimal window with a Metal pipeline and no
`ui` page model or components. That measurement was correct for what it built and
has not been re-measured; it is not the size of an application written with
`ui`. The growth is attributed in
`2026-11-12-size-attribution-darwin-arm64.md`: feature accretion in the
always-reachable core (`gfx`, `ui`, `app`) and the `ui` layer linking widget
measurement code a page declares.

## Not measured here

Idle CPU, idle GPU submissions, resident memory and time to first frame were not
re-measured for this report; the figures still quoted for them come from the M0
report on the date it names.
