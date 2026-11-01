//go:build linux && amd64

package main

/*
#cgo CFLAGS: -I${SRCDIR}/../../third_party/wgpu-native/ffi -I${SRCDIR}/../../third_party/wgpu-native/ffi/webgpu-headers
#include <stdint.h>
#include "wgpu.h"

static WGPUFuture call_wgpu_instance_request_adapter(
    uintptr_t function, uintptr_t instance,
    const WGPURequestAdapterOptions *options,
    const WGPURequestAdapterCallbackInfo *callback_info) {
  typedef WGPUFuture (*function_type)(
      WGPUInstance, const WGPURequestAdapterOptions *,
      WGPURequestAdapterCallbackInfo);
  return ((function_type)function)((WGPUInstance)instance, options,
                                   *callback_info);
}

static WGPUFuture call_wgpu_adapter_request_device(
    uintptr_t function, uintptr_t adapter,
    const WGPUDeviceDescriptor *descriptor,
    const WGPURequestDeviceCallbackInfo *callback_info) {
  typedef WGPUFuture (*function_type)(
      WGPUAdapter, const WGPUDeviceDescriptor *,
      WGPURequestDeviceCallbackInfo);
  return ((function_type)function)((WGPUAdapter)adapter, descriptor,
                                   *callback_info);
}

static void call_wgpu_surface_capabilities_free_members(
    uintptr_t function, const WGPUSurfaceCapabilities *capabilities) {
  typedef void (*function_type)(WGPUSurfaceCapabilities);
  ((function_type)function)(*capabilities);
}

static uint32_t first_surface_format(
    const WGPUSurfaceCapabilities *capabilities) {
  return capabilities->formatCount == 0 ? 0 : capabilities->formats[0];
}

static uint32_t first_surface_alpha_mode(
    const WGPUSurfaceCapabilities *capabilities) {
  return capabilities->alphaModeCount == 0 ? 0 : capabilities->alphaModes[0];
}
*/
import "C"

import "unsafe"

func callInstanceRequestAdapter(function, instance uintptr, options, callbackInfo unsafe.Pointer) uint64 {
	future := C.call_wgpu_instance_request_adapter(
		C.uintptr_t(function),
		C.uintptr_t(instance),
		(*C.WGPURequestAdapterOptions)(options),
		(*C.WGPURequestAdapterCallbackInfo)(callbackInfo),
	)
	return uint64(future.id)
}

func callAdapterRequestDevice(function, adapter uintptr, descriptor, callbackInfo unsafe.Pointer) uint64 {
	future := C.call_wgpu_adapter_request_device(
		C.uintptr_t(function),
		C.uintptr_t(adapter),
		(*C.WGPUDeviceDescriptor)(descriptor),
		(*C.WGPURequestDeviceCallbackInfo)(callbackInfo),
	)
	return uint64(future.id)
}

func callSurfaceCapabilitiesFreeMembers(function uintptr, capabilities unsafe.Pointer) {
	C.call_wgpu_surface_capabilities_free_members(
		C.uintptr_t(function),
		(*C.WGPUSurfaceCapabilities)(capabilities),
	)
}

func firstSurfaceFormat(capabilities unsafe.Pointer) uint32 {
	return uint32(C.first_surface_format(
		(*C.WGPUSurfaceCapabilities)(capabilities),
	))
}

func firstSurfaceAlphaMode(capabilities unsafe.Pointer) uint32 {
	return uint32(C.first_surface_alpha_mode(
		(*C.WGPUSurfaceCapabilities)(capabilities),
	))
}
