//go:build linux && amd64

package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
)

const (
	rtldNow               = 2
	wmDeleteClientMessage = 33
	destroyNotify         = 17
	structureNotifyMask   = 1 << 17
	textureUsageRender    = 0x10
	presentModeFIFO       = 1
	alphaModeAuto         = 0
	callbackAllowProcess  = 2
	statusSuccess         = 1
	surfaceSuccessOptimal = 1
	surfaceSuccessSubopt  = 2
	surfaceTimeout        = 3
)

type dllChainedStruct struct {
	Next  uintptr
	SType uint32
	_     uint32
}

type dllStringView struct {
	Data   uintptr
	Length uintptr
}

type dllSurfaceSourceXlibWindow struct {
	Chain   dllChainedStruct
	Display uintptr
	Window  uint64
}

type dllSurfaceDescriptor struct {
	Next  uintptr
	Label dllStringView
}

type dllRequestAdapterOptions struct {
	NextInChain       uintptr
	FeatureLevel      uint32
	PowerPreference   uint32
	ForceFallback     uint32
	BackendType       uint32
	CompatibleSurface uintptr
}

type dllCallbackInfo struct {
	NextInChain uintptr
	Mode        uint32
	_           uint32
	Callback    uintptr
	Userdata1   uintptr
	Userdata2   uintptr
}

type dllRequestState struct {
	Status uintptr
	Handle uintptr
	Done   uintptr
}

type dllSurfaceCapabilities struct {
	NextInChain      uintptr
	Usages           uint64
	FormatCount      uintptr
	Formats          uintptr
	PresentModeCount uintptr
	PresentModes     uintptr
	AlphaModeCount   uintptr
	AlphaModes       uintptr
}

type dllSurfaceConfiguration struct {
	NextInChain     uintptr
	Device          uintptr
	Format          uint32
	_               uint32
	Usage           uint64
	Width           uint32
	Height          uint32
	ViewFormatCount uintptr
	ViewFormats     uintptr
	AlphaMode       uint32
	PresentMode     uint32
}

type dllShaderSourceWGSL struct {
	Chain dllChainedStruct
	Code  dllStringView
}

type dllShaderModuleDescriptor struct {
	Next  uintptr
	Label dllStringView
}

type dllVertexState struct {
	NextInChain   uintptr
	Module        uintptr
	EntryPoint    dllStringView
	ConstantCount uintptr
	Constants     uintptr
	BufferCount   uintptr
	Buffers       uintptr
}

type dllPrimitiveState struct {
	NextInChain      uintptr
	Topology         uint32
	StripIndexFormat uint32
	FrontFace        uint32
	CullMode         uint32
	UnclippedDepth   uint32
	_                uint32
}

type dllMultisampleState struct {
	NextInChain     uintptr
	Count           uint32
	Mask            uint32
	AlphaToCoverage uint32
	_               uint32
}

type dllColorTargetState struct {
	NextInChain uintptr
	Format      uint32
	_           uint32
	Blend       uintptr
	WriteMask   uint64
}

type dllFragmentState struct {
	NextInChain   uintptr
	Module        uintptr
	EntryPoint    dllStringView
	ConstantCount uintptr
	Constants     uintptr
	TargetCount   uintptr
	Targets       uintptr
}

type dllRenderPipelineDescriptor struct {
	NextInChain  uintptr
	Label        dllStringView
	Layout       uintptr
	Vertex       dllVertexState
	Primitive    dllPrimitiveState
	DepthStencil uintptr
	Multisample  dllMultisampleState
	Fragment     uintptr
}

type dllSurfaceTexture struct {
	NextInChain uintptr
	Texture     uintptr
	Status      uint32
	_           uint32
}

type dllCommandEncoderDescriptor struct {
	Next  uintptr
	Label dllStringView
}

type dllRenderPassColorAttachment struct {
	NextInChain   uintptr
	View          uintptr
	DepthSlice    uint32
	_             uint32
	ResolveTarget uintptr
	LoadOp        uint32
	StoreOp       uint32
	ClearR        float64
	ClearG        float64
	ClearB        float64
	ClearA        float64
}

type dllRenderPassDescriptor struct {
	NextInChain          uintptr
	Label                dllStringView
	ColorAttachmentCount uintptr
	ColorAttachments     uintptr
	DepthStencil         uintptr
	OcclusionQuerySet    uintptr
	TimestampWrites      uintptr
}

type dllCommandBufferDescriptor struct {
	Next  uintptr
	Label dllStringView
}

type dllXEvent struct {
	Type        int32
	_           uint32
	Serial      uint64
	SendEvent   int32
	_           uint32
	Display     uintptr
	Window      uint64
	MessageType uint64
	Format      int32
	_           uint32
	Data        [5]int64
	_           [96]byte
}

type nativeAPI struct {
	setLogLevel                   func(uint32)
	getVersion                    func() uint32
	createInstance                func(uintptr) uintptr
	instanceRelease               func(uintptr)
	instanceCreateSurface         func(uintptr, uintptr) uintptr
	instanceProcessEvents         func(uintptr)
	instanceRequestAdapter        uintptr
	adapterRelease                func(uintptr)
	adapterRequestDevice          uintptr
	deviceRelease                 func(uintptr)
	deviceGetQueue                func(uintptr) uintptr
	queueRelease                  func(uintptr)
	surfaceGetCapabilities        func(uintptr, uintptr, uintptr) uint32
	surfaceConfigure              func(uintptr, uintptr)
	surfaceGetCurrentTexture      func(uintptr, uintptr)
	surfacePresent                func(uintptr) uint32
	surfaceRelease                func(uintptr)
	surfaceCapabilitiesFree       uintptr
	deviceCreateShaderModule      func(uintptr, uintptr) uintptr
	shaderModuleRelease           func(uintptr)
	deviceCreateRenderPipeline    func(uintptr, uintptr) uintptr
	renderPipelineRelease         func(uintptr)
	textureCreateView             func(uintptr, uintptr) uintptr
	textureViewRelease            func(uintptr)
	textureRelease                func(uintptr)
	deviceCreateCommandEncoder    func(uintptr, uintptr) uintptr
	commandEncoderBeginRenderPass func(uintptr, uintptr) uintptr
	renderPassEncoderSetPipeline  func(uintptr, uintptr)
	renderPassEncoderDraw         func(uintptr, uint32, uint32, uint32, uint32)
	renderPassEncoderEnd          func(uintptr)
	renderPassEncoderRelease      func(uintptr)
	commandEncoderFinish          func(uintptr, uintptr) uintptr
	commandEncoderRelease         func(uintptr)
	commandBufferRelease          func(uintptr)
	queueSubmit                   func(uintptr, uint64, uintptr)
}

type x11API struct {
	openDisplay        func(uintptr) uintptr
	defaultScreen      func(uintptr) int32
	rootWindow         func(uintptr, int32) uint64
	blackPixel         func(uintptr, int32) uint64
	createSimpleWindow func(uintptr, uint64, int32, int32, uint32, uint32, uint32, uint64, uint64) uint64
	storeName          func(uintptr, uint64, string) int32
	selectInput        func(uintptr, uint64, int64) int32
	internAtom         func(uintptr, string, int32) uint64
	setWMProtocols     func(uintptr, uint64, *uint64, int32) int32
	mapWindow          func(uintptr, uint64) int32
	pending            func(uintptr) int32
	nextEvent          func(uintptr, *dllXEvent) int32
	destroyWindow      func(uintptr, uint64) int32
	closeDisplay       func(uintptr) int32
}

func bindFunc(library uintptr, name string, target any) error {
	address, err := purego.Dlsym(library, name)
	if err != nil {
		return fmt.Errorf("resolve %s: %w", name, err)
	}
	purego.RegisterFunc(target, address)
	return nil
}

func bindNativeAPI(library uintptr) (nativeAPI, error) {
	var api nativeAPI
	functions := []struct {
		name   string
		target any
	}{
		{"wgpuSetLogLevel", &api.setLogLevel},
		{"wgpuGetVersion", &api.getVersion},
		{"wgpuCreateInstance", &api.createInstance},
		{"wgpuInstanceRelease", &api.instanceRelease},
		{"wgpuInstanceCreateSurface", &api.instanceCreateSurface},
		{"wgpuInstanceProcessEvents", &api.instanceProcessEvents},
		{"wgpuAdapterRelease", &api.adapterRelease},
		{"wgpuDeviceRelease", &api.deviceRelease},
		{"wgpuDeviceGetQueue", &api.deviceGetQueue},
		{"wgpuQueueRelease", &api.queueRelease},
		{"wgpuSurfaceGetCapabilities", &api.surfaceGetCapabilities},
		{"wgpuSurfaceConfigure", &api.surfaceConfigure},
		{"wgpuSurfaceGetCurrentTexture", &api.surfaceGetCurrentTexture},
		{"wgpuSurfacePresent", &api.surfacePresent},
		{"wgpuSurfaceRelease", &api.surfaceRelease},
		{"wgpuDeviceCreateShaderModule", &api.deviceCreateShaderModule},
		{"wgpuShaderModuleRelease", &api.shaderModuleRelease},
		{"wgpuDeviceCreateRenderPipeline", &api.deviceCreateRenderPipeline},
		{"wgpuRenderPipelineRelease", &api.renderPipelineRelease},
		{"wgpuTextureCreateView", &api.textureCreateView},
		{"wgpuTextureViewRelease", &api.textureViewRelease},
		{"wgpuTextureRelease", &api.textureRelease},
		{"wgpuDeviceCreateCommandEncoder", &api.deviceCreateCommandEncoder},
		{"wgpuCommandEncoderBeginRenderPass", &api.commandEncoderBeginRenderPass},
		{"wgpuRenderPassEncoderSetPipeline", &api.renderPassEncoderSetPipeline},
		{"wgpuRenderPassEncoderDraw", &api.renderPassEncoderDraw},
		{"wgpuRenderPassEncoderEnd", &api.renderPassEncoderEnd},
		{"wgpuRenderPassEncoderRelease", &api.renderPassEncoderRelease},
		{"wgpuCommandEncoderFinish", &api.commandEncoderFinish},
		{"wgpuCommandEncoderRelease", &api.commandEncoderRelease},
		{"wgpuCommandBufferRelease", &api.commandBufferRelease},
		{"wgpuQueueSubmit", &api.queueSubmit},
	}
	for _, function := range functions {
		if err := bindFunc(library, function.name, function.target); err != nil {
			return nativeAPI{}, err
		}
	}
	for _, function := range []struct {
		name   string
		target *uintptr
	}{
		{"wgpuInstanceRequestAdapter", &api.instanceRequestAdapter},
		{"wgpuAdapterRequestDevice", &api.adapterRequestDevice},
		{"wgpuSurfaceCapabilitiesFreeMembers", &api.surfaceCapabilitiesFree},
	} {
		address, err := purego.Dlsym(library, function.name)
		if err != nil {
			return nativeAPI{}, fmt.Errorf("resolve %s: %w", function.name, err)
		}
		*function.target = address
	}
	return api, nil
}

func bindX11API(library uintptr) (x11API, error) {
	var api x11API
	functions := []struct {
		name   string
		target any
	}{
		{"XOpenDisplay", &api.openDisplay},
		{"XDefaultScreen", &api.defaultScreen},
		{"XRootWindow", &api.rootWindow},
		{"XBlackPixel", &api.blackPixel},
		{"XCreateSimpleWindow", &api.createSimpleWindow},
		{"XStoreName", &api.storeName},
		{"XSelectInput", &api.selectInput},
		{"XInternAtom", &api.internAtom},
		{"XSetWMProtocols", &api.setWMProtocols},
		{"XMapWindow", &api.mapWindow},
		{"XPending", &api.pending},
		{"XNextEvent", &api.nextEvent},
		{"XDestroyWindow", &api.destroyWindow},
		{"XCloseDisplay", &api.closeDisplay},
	}
	for _, function := range functions {
		if err := bindFunc(library, function.name, function.target); err != nil {
			return x11API{}, err
		}
	}
	return api, nil
}

func openNativeLibrary() (uintptr, string, error) {
	if path := os.Getenv("WGPU_NATIVE_PATH"); path != "" {
		handle, err := purego.Dlopen(path, rtldNow)
		if err != nil {
			return 0, "", fmt.Errorf("load WGPU_NATIVE_PATH %q: %w", path, err)
		}
		return handle, path, nil
	}

	candidates := []string{
		filepath.Join("third_party", "wgpu-native", "target", "x86_64-unknown-linux-gnu", "debug", "libwgpu_native.so"),
		filepath.Join("lib", "libwgpu_native.so"),
		"libwgpu_native.so",
	}
	var loadErrors []error
	for _, path := range candidates {
		absolute, err := filepath.Abs(path)
		if err != nil {
			loadErrors = append(loadErrors, err)
			continue
		}
		if _, err := os.Stat(absolute); err != nil {
			continue
		}
		handle, err := purego.Dlopen(absolute, rtldNow)
		if err == nil {
			return handle, absolute, nil
		}
		loadErrors = append(loadErrors, fmt.Errorf("load %q: %w", absolute, err))
	}
	handle, err := purego.Dlopen("libwgpu_native.so", rtldNow)
	if err == nil {
		return handle, "libwgpu_native.so", nil
	}
	loadErrors = append(loadErrors, err)
	return 0, "", fmt.Errorf("could not load libwgpu_native.so: %w", errors.Join(loadErrors...))
}

func openWindow(api x11API) (uintptr, uint64, uint64, error) {
	display := api.openDisplay(0)
	if display == 0 {
		return 0, 0, 0, errors.New("XOpenDisplay failed; check DISPLAY and X server access")
	}
	screen := api.defaultScreen(display)
	root := api.rootWindow(display, screen)
	black := api.blackPixel(display, screen)
	window := api.createSimpleWindow(display, root, 100, 100, 640, 480, 0, black, black)
	if window == 0 {
		api.closeDisplay(display)
		return 0, 0, 0, errors.New("XCreateSimpleWindow failed")
	}
	api.storeName(display, window, "triangle [Go + wgpu-native.so]")
	api.selectInput(display, window, structureNotifyMask)
	wmDelete := api.internAtom(display, "WM_DELETE_WINDOW", 0)
	if wmDelete == 0 {
		api.destroyWindow(display, window)
		api.closeDisplay(display)
		return 0, 0, 0, errors.New("XInternAtom(WM_DELETE_WINDOW) failed")
	}
	if api.setWMProtocols(display, window, &wmDelete, 1) == 0 {
		api.destroyWindow(display, window)
		api.closeDisplay(display)
		return 0, 0, 0, errors.New("XSetWMProtocols failed")
	}
	api.mapWindow(display, window)
	runtime.KeepAlive(&wmDelete)
	return display, window, wmDelete, nil
}

func makeRequestCallback() uintptr {
	return purego.NewCallback(func(status, handle, _messageData, _messageLength uintptr, userdata1, _userdata2 unsafe.Pointer) uintptr {
		state := (*dllRequestState)(userdata1)
		state.Status = status
		state.Handle = handle
		state.Done = 1
		return 0
	})
}

func waitForRequest(api nativeAPI, instance, future uintptr, state *dllRequestState, label string) (uintptr, error) {
	deadline := time.Now().Add(30 * time.Second)
	for state.Done == 0 {
		api.instanceProcessEvents(instance)
		if time.Now().After(deadline) {
			return 0, fmt.Errorf("%s callback timed out (future %#x)", label, future)
		}
		time.Sleep(time.Millisecond)
	}
	if state.Status != statusSuccess || state.Handle == 0 {
		return 0, fmt.Errorf("%s failed: status=%d", label, state.Status)
	}
	return state.Handle, nil
}

func createPipeline(api nativeAPI, device uintptr, format uint32) (uintptr, error) {
	shaderCode := []byte("@vertex\nfn vs_main(@builtin(vertex_index) i: u32) -> @builtin(position) vec4f {\n  var p = array<vec2f, 3>(vec2f(0.0, 0.5), vec2f(-0.5, -0.5), vec2f(0.5, -0.5));\n  return vec4f(p[i], 0.0, 1.0);\n}\n@fragment\nfn fs_main() -> @location(0) vec4f { return vec4f(1.0, 0.0, 0.0, 1.0); }\n")
	shaderSource := dllShaderSourceWGSL{
		Chain: dllChainedStruct{SType: 2},
		Code:  dllStringView{Data: uintptr(unsafe.Pointer(&shaderCode[0])), Length: uintptr(len(shaderCode))},
	}
	shaderDescriptor := dllShaderModuleDescriptor{Next: uintptr(unsafe.Pointer(&shaderSource))}
	shader := api.deviceCreateShaderModule(device, uintptr(unsafe.Pointer(&shaderDescriptor)))
	runtime.KeepAlive(shaderCode)
	if shader == 0 {
		return 0, errors.New("wgpuDeviceCreateShaderModule returned NULL")
	}
	defer api.shaderModuleRelease(shader)
	runtime.KeepAlive(&shaderSource)
	runtime.KeepAlive(&shaderDescriptor)

	vertexEntry := []byte("vs_main")
	fragmentEntry := []byte("fs_main")
	target := dllColorTargetState{Format: format, WriteMask: 0xF}
	fragment := dllFragmentState{
		Module:      shader,
		EntryPoint:  dllStringView{Data: uintptr(unsafe.Pointer(&fragmentEntry[0])), Length: uintptr(len(fragmentEntry))},
		TargetCount: 1,
		Targets:     uintptr(unsafe.Pointer(&target)),
	}
	pipelineDescriptor := dllRenderPipelineDescriptor{
		Vertex: dllVertexState{
			Module:     shader,
			EntryPoint: dllStringView{Data: uintptr(unsafe.Pointer(&vertexEntry[0])), Length: uintptr(len(vertexEntry))},
		},
		Primitive: dllPrimitiveState{
			Topology:  4,
			FrontFace: 1,
			CullMode:  1,
		},
		Multisample: dllMultisampleState{Count: 1, Mask: 0xFFFFFFFF},
		Fragment:    uintptr(unsafe.Pointer(&fragment)),
	}
	pipeline := api.deviceCreateRenderPipeline(device, uintptr(unsafe.Pointer(&pipelineDescriptor)))
	runtime.KeepAlive(vertexEntry)
	runtime.KeepAlive(fragmentEntry)
	runtime.KeepAlive(target)
	runtime.KeepAlive(fragment)
	runtime.KeepAlive(pipelineDescriptor)
	if pipeline == 0 {
		return 0, errors.New("wgpuDeviceCreateRenderPipeline returned NULL")
	}
	return pipeline, nil
}

func renderFrame(api nativeAPI, surface, device, queue, pipeline uintptr) error {
	var current dllSurfaceTexture
	api.surfaceGetCurrentTexture(surface, uintptr(unsafe.Pointer(&current)))
	if current.Status == surfaceTimeout {
		return nil
	}
	if (current.Status != surfaceSuccessOptimal && current.Status != surfaceSuccessSubopt) || current.Texture == 0 {
		return fmt.Errorf("wgpuSurfaceGetCurrentTexture failed: status=%d", current.Status)
	}
	defer api.textureRelease(current.Texture)

	view := api.textureCreateView(current.Texture, 0)
	if view == 0 {
		return errors.New("wgpuTextureCreateView returned NULL")
	}
	defer api.textureViewRelease(view)

	color := dllRenderPassColorAttachment{
		View: view, DepthSlice: 0xFFFFFFFF, LoadOp: 2, StoreOp: 1,
		ClearR: 0.08, ClearG: 0.08, ClearB: 0.12, ClearA: 1,
	}
	passDescriptor := dllRenderPassDescriptor{
		ColorAttachmentCount: 1,
		ColorAttachments:     uintptr(unsafe.Pointer(&color)),
	}
	encoder := api.deviceCreateCommandEncoder(device, uintptr(unsafe.Pointer(&dllCommandEncoderDescriptor{})))
	if encoder == 0 {
		return errors.New("wgpuDeviceCreateCommandEncoder returned NULL")
	}
	defer api.commandEncoderRelease(encoder)
	pass := api.commandEncoderBeginRenderPass(encoder, uintptr(unsafe.Pointer(&passDescriptor)))
	if pass == 0 {
		return errors.New("wgpuCommandEncoderBeginRenderPass returned NULL")
	}
	api.renderPassEncoderSetPipeline(pass, pipeline)
	api.renderPassEncoderDraw(pass, 3, 1, 0, 0)
	api.renderPassEncoderEnd(pass)
	api.renderPassEncoderRelease(pass)
	runtime.KeepAlive(color)
	runtime.KeepAlive(passDescriptor)

	commandBuffer := api.commandEncoderFinish(encoder, uintptr(unsafe.Pointer(&dllCommandBufferDescriptor{})))
	if commandBuffer == 0 {
		return errors.New("wgpuCommandEncoderFinish returned NULL")
	}
	defer api.commandBufferRelease(commandBuffer)
	api.queueSubmit(queue, 1, uintptr(unsafe.Pointer(&commandBuffer)))
	api.surfacePresent(surface)
	return nil
}

func run() (result error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	nativeLibrary, libraryPath, err := openNativeLibrary()
	if err != nil {
		return err
	}
	defer purego.Dlclose(nativeLibrary)
	api, err := bindNativeAPI(nativeLibrary)
	if err != nil {
		return err
	}

	x11Library, err := purego.Dlopen("libX11.so.6", rtldNow)
	if err != nil {
		return fmt.Errorf("load libX11.so.6: %w", err)
	}
	defer purego.Dlclose(x11Library)
	x11, err := bindX11API(x11Library)
	if err != nil {
		return err
	}
	display, window, wmDelete, err := openWindow(x11)
	if err != nil {
		return err
	}
	defer x11.closeDisplay(display)
	defer x11.destroyWindow(display, window)

	fmt.Printf("loaded wgpu-native shared library: %s\n", libraryPath)
	api.setLogLevel(0)
	fmt.Printf("wgpu-native SO version: %d\n", api.getVersion())

	instance := api.createInstance(0)
	if instance == 0 {
		return errors.New("wgpuCreateInstance returned NULL")
	}
	defer api.instanceRelease(instance)

	source := dllSurfaceSourceXlibWindow{
		Chain:   dllChainedStruct{SType: 6},
		Display: display,
		Window:  window,
	}
	surfaceDescriptor := dllSurfaceDescriptor{Next: uintptr(unsafe.Pointer(&source))}
	surface := api.instanceCreateSurface(instance, uintptr(unsafe.Pointer(&surfaceDescriptor)))
	runtime.KeepAlive(source)
	runtime.KeepAlive(surfaceDescriptor)
	if surface == 0 {
		return errors.New("wgpuInstanceCreateSurface returned NULL")
	}
	defer api.surfaceRelease(surface)

	adapterOptions := dllRequestAdapterOptions{CompatibleSurface: surface}
	adapterState := new(dllRequestState)
	var adapterPinner runtime.Pinner
	adapterPinner.Pin(adapterState)
	defer adapterPinner.Unpin()
	adapterCallback := makeRequestCallback()
	adapterCallbackInfo := dllCallbackInfo{
		Mode: callbackAllowProcess, Callback: adapterCallback,
		Userdata1: uintptr(unsafe.Pointer(adapterState)),
	}
	future := callInstanceRequestAdapter(
		api.instanceRequestAdapter,
		instance,
		unsafe.Pointer(&adapterOptions),
		unsafe.Pointer(&adapterCallbackInfo),
	)
	adapter, err := waitForRequest(api, instance, uintptr(future), adapterState, "wgpuInstanceRequestAdapter")
	runtime.KeepAlive(adapterState)
	if err != nil {
		return err
	}
	defer api.adapterRelease(adapter)

	deviceState := new(dllRequestState)
	var devicePinner runtime.Pinner
	devicePinner.Pin(deviceState)
	defer devicePinner.Unpin()
	deviceCallback := makeRequestCallback()
	deviceCallbackInfo := dllCallbackInfo{
		Mode: callbackAllowProcess, Callback: deviceCallback,
		Userdata1: uintptr(unsafe.Pointer(deviceState)),
	}
	deviceFuture := callAdapterRequestDevice(
		api.adapterRequestDevice,
		adapter,
		nil,
		unsafe.Pointer(&deviceCallbackInfo),
	)
	device, err := waitForRequest(api, instance, uintptr(deviceFuture), deviceState, "wgpuAdapterRequestDevice")
	runtime.KeepAlive(deviceState)
	if err != nil {
		return err
	}
	defer api.deviceRelease(device)

	queue := api.deviceGetQueue(device)
	if queue == 0 {
		return errors.New("wgpuDeviceGetQueue returned NULL")
	}
	defer api.queueRelease(queue)

	var capabilities dllSurfaceCapabilities
	if api.surfaceGetCapabilities(surface, adapter, uintptr(unsafe.Pointer(&capabilities))) != statusSuccess ||
		capabilities.FormatCount == 0 || capabilities.Formats == 0 ||
		capabilities.AlphaModeCount == 0 || capabilities.AlphaModes == 0 {
		return errors.New("wgpuSurfaceGetCapabilities failed or returned no formats")
	}
	format := firstSurfaceFormat(unsafe.Pointer(&capabilities))
	alphaMode := firstSurfaceAlphaMode(unsafe.Pointer(&capabilities))

	config := dllSurfaceConfiguration{
		Device: device, Format: format, Usage: textureUsageRender,
		Width: 640, Height: 480, AlphaMode: alphaMode, PresentMode: presentModeFIFO,
	}
	api.surfaceConfigure(surface, uintptr(unsafe.Pointer(&config)))
	callSurfaceCapabilitiesFreeMembers(
		api.surfaceCapabilitiesFree,
		unsafe.Pointer(&capabilities),
	)
	pipeline, err := createPipeline(api, device, format)
	if err != nil {
		return err
	}
	defer api.renderPipelineRelease(pipeline)

	fmt.Println("Rendering triangle. Close the window to exit.")
	frames := 0
	running := true
	for running {
		for x11.pending(display) > 0 {
			var event dllXEvent
			x11.nextEvent(display, &event)
			switch event.Type {
			case wmDeleteClientMessage:
				if event.Format == 32 && event.Data[0] == int64(wmDelete) {
					running = false
				}
			case destroyNotify:
				running = false
			}
		}
		if !running {
			break
		}
		if err := renderFrame(api, surface, device, queue, pipeline); err != nil {
			return err
		}
		api.instanceProcessEvents(instance)
		frames++
		if frames == 1 || frames%120 == 0 {
			fmt.Printf("rendered frames: %d\n", frames)
		}
		time.Sleep(16 * time.Millisecond)
	}
	fmt.Printf("render loop stopped after %d frames\n", frames)
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
