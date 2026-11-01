//go:build linux && amd64

package main

import (
	"fmt"
	"runtime"

	"github.com/ebitengine/purego"
	"github.com/gogpu/gputypes"
	_ "github.com/kanryu/wgpu-static/internal/wgpunative_native"
	"github.com/kanryu/wgpu-static/wgpu"
)

const (
	windowWidth        = 640
	windowHeight       = 480
	structureNotify    = 1 << 17
	clientMessageEvent = 33
)

type xEvent struct {
	eventType   int32
	_           uint32
	serial      uint64
	sendEvent   int32
	_           uint32
	display     uintptr
	window      uint64
	messageType uint64
	format      int32
	_           uint32
	data        [5]int64
	_           [96]byte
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
	nextEvent          func(uintptr, *xEvent) int32
	destroyWindow      func(uintptr, uint64) int32
	closeDisplay       func(uintptr) int32
}

type nativeWindow struct {
	x11      x11API
	display  uintptr
	window   uint64
	wmDelete uint64
}

func bindX11() (uintptr, x11API, error) {
	library, err := purego.Dlopen("libX11.so.6", purego.RTLD_NOW)
	if err != nil {
		return 0, x11API{}, fmt.Errorf("load libX11.so.6: %w", err)
	}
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
		address, err := purego.Dlsym(library, function.name)
		if err != nil {
			_ = purego.Dlclose(library)
			return 0, x11API{}, fmt.Errorf("resolve %s: %w", function.name, err)
		}
		purego.RegisterFunc(function.target, address)
	}
	return library, api, nil
}

func newWindow(api x11API) (*nativeWindow, error) {
	display := api.openDisplay(0)
	if display == 0 {
		return nil, fmt.Errorf("XOpenDisplay failed; check DISPLAY and X server access")
	}
	screen := api.defaultScreen(display)
	window := api.createSimpleWindow(display, api.rootWindow(display, screen),
		100, 100, windowWidth, windowHeight, 0,
		api.blackPixel(display, screen), api.blackPixel(display, screen))
	if window == 0 {
		api.closeDisplay(display)
		return nil, fmt.Errorf("XCreateSimpleWindow failed")
	}
	api.storeName(display, window, "triangle [wgpu-static + Go]")
	api.selectInput(display, window, structureNotify)
	wmDelete := api.internAtom(display, "WM_DELETE_WINDOW", 0)
	if wmDelete == 0 || api.setWMProtocols(display, window, &wmDelete, 1) == 0 {
		api.destroyWindow(display, window)
		api.closeDisplay(display)
		return nil, fmt.Errorf("configure WM_DELETE_WINDOW protocol failed")
	}
	api.mapWindow(display, window)
	runtime.KeepAlive(&wmDelete)
	return &nativeWindow{x11: api, display: display, window: window, wmDelete: wmDelete}, nil
}

func (w *nativeWindow) poll() bool {
	for w.x11.pending(w.display) > 0 {
		var event xEvent
		w.x11.nextEvent(w.display, &event)
		if event.eventType == clientMessageEvent && uint64(event.data[0]) == w.wmDelete {
			return false
		}
	}
	return true
}

func (w *nativeWindow) close() {
	w.x11.destroyWindow(w.display, w.window)
	w.x11.closeDisplay(w.display)
}

func main() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	fmt.Println("initializing static wgpu-native")
	if err := wgpu.Init(); err != nil {
		panic(err)
	}
	fmt.Println("opening X11 window")
	x11Library, x11, err := bindX11()
	if err != nil {
		panic(err)
	}
	defer purego.Dlclose(x11Library)

	window, err := newWindow(x11)
	if err != nil {
		panic(err)
	}
	defer window.close()

	fmt.Println("creating instance and surface")
	instance, err := wgpu.CreateInstance(nil)
	if err != nil {
		panic(err)
	}
	defer instance.Release()

	surface, err := instance.CreateSurfaceFromXlibWindow(window.display, window.window)
	if err != nil {
		panic(err)
	}
	defer surface.Release()

	fmt.Println("requesting adapter")
	adapter, err := instance.RequestAdapterWithEventPump(
		&wgpu.RequestAdapterOptions{CompatibleSurface: surface},
		window.poll,
	)
	if err != nil {
		panic(err)
	}
	defer adapter.Release()

	fmt.Println("requesting device")
	device, err := adapter.RequestDeviceWithEventPump(nil, window.poll)
	if err != nil {
		panic(err)
	}
	defer device.Release()
	queue := device.Queue()
	defer queue.Release()

	fmt.Println("creating render pipeline")
	shader, err := device.CreateShaderModuleWGSL(shaderSource)
	if err != nil {
		panic(err)
	}
	defer shader.Release()
	layout, err := device.CreatePipelineLayoutSimple(nil)
	if err != nil {
		panic(err)
	}
	defer layout.Release()

	capabilities, err := surface.GetCapabilities(adapter)
	if err != nil {
		panic(err)
	}
	if len(capabilities.Formats) == 0 || len(capabilities.AlphaModes) == 0 {
		panic("surface returned no supported formats or alpha modes")
	}
	if err := surface.Configure(device, &wgpu.SurfaceConfiguration{
		Format: capabilities.Formats[0], Usage: gputypes.TextureUsageRenderAttachment,
		Width: windowWidth, Height: windowHeight, AlphaMode: capabilities.AlphaModes[0],
		PresentMode: gputypes.PresentModeFifo,
	}); err != nil {
		panic(err)
	}
	pipeline, err := device.CreateRenderPipelineSimple(
		layout, shader, "vs_main", shader, "fs_main", capabilities.Formats[0],
	)
	if err != nil {
		panic(err)
	}
	defer pipeline.Release()

	fmt.Println("rendering static wgpu-native triangle; close the window to exit")
	for window.poll() {
		frame, _, err := surface.GetCurrentTexture()
		if err != nil {
			continue
		}
		view, err := frame.Texture.CreateView(nil)
		if err != nil {
			panic(err)
		}
		encoder, err := device.CreateCommandEncoder(nil)
		if err != nil {
			panic(err)
		}
		pass, err := encoder.BeginRenderPass(&wgpu.RenderPassDescriptor{
			ColorAttachments: []wgpu.RenderPassColorAttachment{{
				View: view, LoadOp: gputypes.LoadOpClear, StoreOp: gputypes.StoreOpStore,
				ClearValue: wgpu.Color{R: 0.0, G: 0.2, B: 0.0, A: 1.0},
			}},
		})
		if err != nil {
			panic(err)
		}
		pass.SetPipeline(pipeline)
		pass.Draw(3, 1, 0, 0)
		pass.End()
		commands, err := encoder.Finish()
		if err != nil {
			panic(err)
		}
		_, _ = queue.Submit(commands)
		surface.Present(frame)
		commands.Release()
		encoder.Release()
		view.Release()
		frame.Texture.Release()
	}
}

const shaderSource = `@vertex
fn vs_main(@builtin(vertex_index) index: u32) -> @builtin(position) vec4<f32> {
    let x = f32(i32(index) - 1);
    let y = f32(i32(index & 1u) * 2 - 1);
    return vec4<f32>(x, y, 0.0, 1.0);
}
@fragment
fn fs_main() -> @location(0) vec4<f32> {
    return vec4<f32>(1.0, 0.0, 0.0, 1.0);
}`
