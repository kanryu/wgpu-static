# WGPU native static-link example

This example imports the Hike bindings and blank-imports the package that carries
the platform-specific `wgpu-native` archive. The executable resolves
`wgpuGetVersion` from the statically linked archive.

Run on Windows amd64 from a UCRT64/MSYS2 environment:

```powershell
$env:CGO_ENABLED = "1"
$env:CC = "C:\local\gnu\msys64\ucrt64\bin\clang.exe"
$env:CXX = "C:\local\gnu\msys64\ucrt64\bin\clang++.exe"
go run .
```

The package name is `0.0.0`, so the native version value is `0`:

```text
wgpu-native version: 0
```

On Linux amd64, build the debug static archive and copy it to
`internal/wgpunative_native/wgpunative_native_linux_amd64.syso`. Then run:

```sh
go run -ldflags='-linkmode=external -extldflags=-lm' .
```

The Linux binding uses direct assembly stubs and does not use
`syscall.SyscallN`. It currently exposes the core calls in
`internal/wgpunative/static_core.go`. External linking with `libm` is required
by the Rust static archive.
