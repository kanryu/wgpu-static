//go:build linux && amd64

package wgpunative_native

// #cgo linux,amd64 LDFLAGS: -lm -ldl -lpthread
import "C"

// The Linux static archive leaves these system libraries to the final link.
// This file carries the linker flags without providing a C ABI bridge.
