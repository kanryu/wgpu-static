//go:build linux && amd64

package wgpu

import (
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/kanryu/wgpu-static/internal/wgpunative"
)

var (
	requestAdapterCallbackOnce sync.Once
	requestAdapterCallback     uintptr
	requestDeviceCallbackOnce  sync.Once
	requestDeviceCallback      uintptr
)

func requestAdapterCallbackEntry(status, adapter, messageData, messageLength, userdata1, _ uintptr) uintptr {
	state := (*wgpunative.RequestAdapterCallbackState)(unsafe.Pointer(uintptrToPointer(userdata1)))
	state.Status = status
	state.Adapter = adapter
	state.MessageData = messageData
	state.MessageLength = messageLength
	state.Done = 1
	return 0
}

func requestDeviceCallbackEntry(status, device, messageData, messageLength, userdata1, _ uintptr) uintptr {
	state := (*wgpunative.RequestDeviceCallbackState)(unsafe.Pointer(uintptrToPointer(userdata1)))
	state.Status = status
	state.Device = device
	state.MessageData = messageData
	state.MessageLength = messageLength
	state.Done = 1
	return 0
}

func requestAdapterCallbackPtr() uintptr {
	requestAdapterCallbackOnce.Do(func() {
		requestAdapterCallback = purego.NewCallback(requestAdapterCallbackEntry)
	})
	return requestAdapterCallback
}

func requestDeviceCallbackPtr() uintptr {
	requestDeviceCallbackOnce.Do(func() {
		requestDeviceCallback = purego.NewCallback(requestDeviceCallbackEntry)
	})
	return requestDeviceCallback
}

func uintptrToPointer(value uintptr) unsafe.Pointer {
	return *(*unsafe.Pointer)(unsafe.Pointer(&value))
}
