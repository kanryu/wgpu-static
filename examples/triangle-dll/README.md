# Go triangle with dynamically loaded wgpu-native

The Windows amd64 implementation remains in `main_windows_amd64.go`. On
Linux amd64, `main_linux_amd64.go` dynamically loads `libwgpu_native.so` and
uses Xlib for the window and surface, then renders the WGSL triangle.

Build the debug shared library and run the example from the repository root:

```sh
cargo build \
  --manifest-path third_party/wgpu-native/Cargo.toml \
  --target x86_64-unknown-linux-gnu
WGPU_NATIVE_PATH="$PWD/third_party/wgpu-native/target/x86_64-unknown-linux-gnu/debug/libwgpu_native.so" \
  go run ./examples/triangle-dll
```

The project uses purego to invoke the shared-library and Xlib APIs without
cgo. Install an X server and make it accessible through `DISPLAY`. Close the
window to exit.
