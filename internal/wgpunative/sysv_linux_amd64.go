//go:build linux && amd64

package wgpunative

import "github.com/ebitengine/purego"

//go:uintptrescapes
func callRequestABI(fn, object, descriptor, nextInChain, mode, callback, userdata1, userdata2 uintptr) uint64 {
	result, _, _ := purego.SyscallN(
		requestABITrampolinePtr(),
		fn, object, descriptor, nextInChain, mode, callback, userdata1, userdata2,
	)
	return uint64(result)
}

//go:uintptrescapes
func callSurfaceCapabilitiesFreeMembers(fn, capabilities uintptr) {
	_, _, _ = purego.SyscallN(surfaceCapabilitiesTrampolinePtr(), fn, capabilities)
}

func requestABITrampoline()

func requestABITrampolinePtr() uintptr

func surfaceCapabilitiesTrampoline()

func surfaceCapabilitiesTrampolinePtr() uintptr
