# C triangle with wgpu-native

`main.c` keeps the Windows implementation under `_WIN32` and uses Xlib on
Linux. The Linux path creates an X11 window and continuously renders a red
triangle using the statically linked `wgpu-native` debug archive.

From the repository root, build the Linux debug archive, compile the example,
and run it:

```sh
cargo build \
  --manifest-path ../../third_party/wgpu-native/Cargo.toml \
  --target x86_64-unknown-linux-gnu
cc -std=c11 -O2 -Wall -Wextra \
  -Ithird_party/wgpu-native/ffi \
  -Ithird_party/wgpu-native/ffi/webgpu-headers \
  examples/triangle-c/main.c \
  third_party/wgpu-native/target/x86_64-unknown-linux-gnu/debug/libwgpu_native.a \
  -lX11 -ldl -lpthread -lm \
  -o examples/triangle-c/triangle-c
./examples/triangle-c/triangle-c
```

Install the X11 development package (`libx11-dev`) before compiling. The
program needs an accessible X server; close the window or press Escape to exit.
