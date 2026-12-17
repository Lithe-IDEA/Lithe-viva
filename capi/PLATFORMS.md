# C ABI platform validation

Results of running the issue #107 acceptance script (`capi/test.sh`) and the
package tests on native-architecture machines, on top of `d7a0784` plus the
Windows fixes on this branch. Every run built the C client (`viva_client.c`) for
the host platform, loaded it from the test process and ran the same suite
against both backends: purego (default) and cgo (`-tags capi_cgo`).

## Platforms and toolchains

| Platform | Host | Go | C compiler |
| --- | --- | --- | --- |
| macOS arm64 | Apple silicon Mac, macOS 27.4 (host) | go1.27.4 darwin/arm64 | Apple clang 21.0.0 (arm64-apple-darwin27.4.0) |
| Linux arm64 | Debian 12 (bookworm) aarch64, native arm64 container (OrbStack) | go1.26.12 linux/arm64 | gcc 12.2.0 (Debian 12.2.0-14+deb12u1) |
| Windows amd64 | Real Windows machine, Windows 10.0.26300 amd64, Git Bash (MINGW64) | go1.27.4 windows/amd64 | gcc 16.2.0 (MinGW-W64 x86_64-msvcrt-posix-seh, Brecht Sanders) |

No emulation was used for any result above. Linux ran on the container's
native `aarch64`; Windows was an x64 machine.

## Commands and results

All platforms, with `GOFLAGS=-p=2`:

```sh
sh capi/test.sh
go test -count=1 ./capi/...
```

On Windows these were run from Git Bash (`MINGW64_NT`); `CC` was unset and
`capi/test.sh` and `buildClient` default to `gcc` there. `test.sh` converts
`/tmp/...` paths with `cygpath -m` so Windows-native `go` and `gcc` receive
`C:/...` paths.

| Platform | `sh capi/test.sh` | `go test ./capi/...` | Backend metadata |
| --- | --- | --- | --- |
| macOS arm64 | exit 0, purego and cgo pass | `ok github.com/vivaui/viva/capi` | `purego callbacks=1`, `cgo callbacks=0`, sizes `[32 48 16 24]` |
| Linux arm64 | exit 0, purego and cgo pass | `ok github.com/vivaui/viva/capi` | `purego callbacks=1`, `cgo callbacks=0`, sizes `[32 48 16 24]` |
| Windows amd64 | exit 0, purego and cgo pass | `ok github.com/vivaui/viva/capi` | `purego callbacks=1`, `cgo callbacks=0`, sizes `[32 48 16 24]` |

In every run the generated-file check (`go run ./capi/cmd/capigen -root . -check`)
reported no diff, and the client library sha256 was identical before and after
each backend run (`VIVA_CAPI_CLIENT_UNCHANGED=true`). The client file name is
`libviva_client.dylib` on macOS, `libviva_client.so` on Linux and
`libviva_client.dll` on Windows.

## Linux: graphics dependencies

A bare Go container passes the API, lifecycle, layout and generator tests but
fails the three pixel tests in `style_test.go` because the headless renderer
needs Vulkan and Pango, and the error is not `ErrNoRenderer`. The following
packages made the full suite pass on Debian 12 arm64:

```sh
apt-get install -y --no-install-recommends \
  libpango-1.0-0 libpangocairo-1.0-0 libpangoft2-1.0-0 libcairo2 \
  libvulkan1 mesa-vulkan-drivers fonts-dejavu-core
```

This is a test-environment prerequisite, not a code defect; `style_test.go`
already skips only when the renderer reports `ErrNoRenderer`.

## Windows fixes found by this run

1. `purego.NewCallback` on Windows delegates to `syscall.NewCallback`, which
   requires a function with one pointer-sized (`uintptr`) result. The purego
   backend registered `pureDispatch` returning `int32` and panicked in
   `initPurego` (`compileCallback: expected function with one uintptr-sized
   result`). `pureDispatch` is now split by OS: the Windows version returns
   `uintptr` (the `VivaStatus` value in the low 32 bits, which is what a C
   caller reading `int32` sees). The ABI and the status values are unchanged;
   the Unix signature is untouched.
2. The test harness was Unix-only: `client_test.go`, `layout_test.go`,
   `style_test.go`, `generated_test.go` and the test loader carried
   `darwin || linux` tags, `buildClient` rejected other GOOS, `test.sh`
   assumed Unix library naming and `cc`, and the purego test loader used
   `purego.Dlopen`, which is not available on Windows. The tests now build and
   pass on Windows:
   - `loader_windows_test.go` loads the DLL with
     `LoadLibrary`/`GetProcAddress`/`FreeLibrary` (`golang.org/x/sys/windows`)
     and calls plugin exports through `purego.SyscallN`.
   - `capi/test.sh` and `buildClient` produce `libviva_client.dll` with
     `-shared`, default to `gcc` on MINGW/MSYS/CYGWIN, and use `cygpath -m`
     for the path passed to native Go.
   - The test build tags include `windows`.

## Notes and limits

- Calling convention: `viva.h` declares `VIVA_CALL` as `__cdecl` on Windows.
  On x64 Windows there is a single ABI, and both backends and the MinGW-built
  DLL interoperated with it in these runs.
- Plugin exports on Windows: `VIVA_PLUGIN_EXPORT` in `viva.h` expands to
  `__declspec(dllexport)` on Windows and `visibility("default")` on GCC/clang
  elsewhere, so plugins export `viva_plugin_open` and their own functions on
  toolchains that do not auto-export (for example MSVC). The C test clients use
  it; the MSVC target path was checked with `clang --target=x86_64-pc-windows-msvc
  -fsyntax-only`, not run on Windows. `VIVA_API` is still empty on Windows
  unless `VIVA_BUILDING_HOST` is defined.
- Not validated: Windows arm64, 32-bit targets, MSVC, macOS x86_64, and Linux
  distributions other than Debian 12 arm64. Windows was verified on a real
  machine, not in CI.
