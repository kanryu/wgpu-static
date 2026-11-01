# WGPU native triangle example

This is the Go port of `third_party/wgpu-native/examples/triangle`. It creates
a native window, selects an adapter, creates a render pipeline from the WGSL
triangle shader, and presents a red triangle continuously.

## Windows amd64

The Windows implementation uses a native HWND. Build it from this directory
after the static archive has been built:

```powershell
$env:CGO_ENABLED = "1"
$env:CC = "C:\local\gnu\msys64\ucrt64\bin\clang.exe"
go run .
```

## Linux amd64

The Linux implementation uses Xlib and the statically linked Linux archive.
It requires cgo, a C compiler for Go's external linker, `libX11`, and an active
X display. Cgo is used only to pass the system linker flags declared by
`internal/wgpunative_native/link_linux_amd64.go`; it does not provide an ABI
bridge.

```sh
go run .
```

The `.syso` package is imported so the native archive participates in the
executable link. No runtime `libwgpu_native.so` path or GoFFI loader is used.
Linux amd64 calls use PureGo's SysV trampoline; the by-value callback and
surface-capabilities arguments use dedicated SysV assembly entries.
