#ifdef _WIN32

#define WIN32_LEAN_AND_MEAN
#include <windows.h>

#include "webgpu-headers/webgpu.h"
#include "wgpu.h"

#include <stdio.h>

static const wchar_t kClassName[] = L"WGPUStaticTriangleC";

static void log_callback(WGPULogLevel level, WGPUStringView message,
                         void *userdata) {
  (void)userdata;
  printf("wgpu-log level=%u: %.*s\n", (unsigned)level,
         (int)message.length, message.data ? message.data : "");
}

static LRESULT CALLBACK window_proc(HWND hwnd, UINT message, WPARAM wparam,
                                    LPARAM lparam) {
  (void)wparam;
  (void)lparam;
  if (message == WM_DESTROY) {
    PostQuitMessage(0);
    return 0;
  }
  return DefWindowProcW(hwnd, message, wparam, lparam);
}

static HWND create_window(HINSTANCE instance) {
  WNDCLASSEXW window_class = {0};
  window_class.cbSize = sizeof(window_class);
  window_class.hInstance = instance;
  window_class.lpfnWndProc = window_proc;
  window_class.lpszClassName = kClassName;
  window_class.style = CS_HREDRAW | CS_VREDRAW;

  if (RegisterClassExW(&window_class) == 0 &&
      GetLastError() != ERROR_CLASS_ALREADY_EXISTS) {
    fprintf(stderr, "RegisterClassExW failed: %lu\n", GetLastError());
    return NULL;
  }

  HWND hwnd = CreateWindowExW(0, kClassName, L"triangle [C + wgpu-native]",
                              WS_OVERLAPPEDWINDOW | WS_VISIBLE, 100, 100, 640,
                              480, NULL, NULL, instance, NULL);
  if (hwnd == NULL) {
    fprintf(stderr, "CreateWindowExW failed: %lu\n", GetLastError());
  }
  return hwnd;
}

int main(void) {
  HINSTANCE instance_handle = GetModuleHandleW(NULL);
  HWND hwnd = create_window(instance_handle);
  if (hwnd == NULL) {
    return 1;
  }

  printf("setting wgpu log level: trace\n");
  wgpuSetLogCallback(log_callback, NULL);
  wgpuSetLogLevel(WGPULogLevel_Trace);
  printf("creating instance\n");
  WGPUInstance instance = wgpuCreateInstance(NULL);
  if (instance == NULL) {
    fprintf(stderr, "wgpuCreateInstance failed\n");
    DestroyWindow(hwnd);
    return 2;
  }

  WGPUSurfaceSourceWindowsHWND source = {
      .chain =
          {
              .next = NULL,
              .sType = WGPUSType_SurfaceSourceWindowsHWND,
          },
      .hinstance = instance_handle,
      .hwnd = hwnd,
  };
  WGPUSurfaceDescriptor descriptor = {
      .nextInChain = (const WGPUChainedStruct *)&source,
      .label = WGPU_STRING_VIEW_INIT,
  };

  printf("creating surface\n");
  WGPUSurface surface = wgpuInstanceCreateSurface(instance, &descriptor);
  if (surface == NULL) {
    fprintf(stderr, "wgpuInstanceCreateSurface failed\n");
    wgpuInstanceRelease(instance);
    DestroyWindow(hwnd);
    return 3;
  }

  printf("surface created successfully\n");
  wgpuSurfaceRelease(surface);
  wgpuInstanceRelease(instance);
  DestroyWindow(hwnd);
  return 0;
}

#elif defined(__linux__)

#define _POSIX_C_SOURCE 199309L

#include "webgpu-headers/webgpu.h"
#include "wgpu.h"

#include <X11/Xatom.h>
#include <X11/Xlib.h>
#include <X11/keysym.h>
#include <stdio.h>
#include <time.h>

typedef struct {
  WGPUAdapter adapter;
  WGPUDevice device;
  WGPURequestAdapterStatus adapter_status;
  WGPURequestDeviceStatus device_status;
  int adapter_done;
  int device_done;
} request_state_t;

static void adapter_callback(WGPURequestAdapterStatus status,
                             WGPUAdapter adapter, WGPUStringView message,
                             void *userdata1, void *userdata2) {
  request_state_t *state = userdata1;
  (void)userdata2;
  state->adapter_status = status;
  state->adapter = adapter;
  state->adapter_done = 1;
  if (status != WGPURequestAdapterStatus_Success) {
    fprintf(stderr, "wgpu adapter request failed: %.*s\n", (int)message.length,
            message.data ? message.data : "");
  }
}

static void device_callback(WGPURequestDeviceStatus status, WGPUDevice device,
                            WGPUStringView message, void *userdata1,
                            void *userdata2) {
  request_state_t *state = userdata1;
  (void)userdata2;
  state->device_status = status;
  state->device = device;
  state->device_done = 1;
  if (status != WGPURequestDeviceStatus_Success) {
    fprintf(stderr, "wgpu device request failed: %.*s\n", (int)message.length,
            message.data ? message.data : "");
  }
}

static void wait_for_request(WGPUInstance instance, int *done) {
  while (!*done) {
    wgpuInstanceProcessEvents(instance);
  }
}

static WGPURenderPipeline create_triangle_pipeline(WGPUDevice device,
                                                  WGPUTextureFormat format) {
  static const char shader_code[] =
      "@vertex\n"
      "fn vs_main(@builtin(vertex_index) index: u32) -> "
      "@builtin(position) vec4<f32> {\n"
      "    let x = f32(i32(index) - 1);\n"
      "    let y = f32(i32(index & 1u) * 2 - 1);\n"
      "    return vec4<f32>(x, y, 0.0, 1.0);\n"
      "}\n"
      "@fragment\n"
      "fn fs_main() -> @location(0) vec4<f32> {\n"
      "    return vec4<f32>(1.0, 0.0, 0.0, 1.0);\n"
      "}";
  WGPUShaderSourceWGSL shader_source = {
      .chain = {.next = NULL, .sType = WGPUSType_ShaderSourceWGSL},
      .code = {shader_code, sizeof(shader_code) - 1},
  };
  WGPUShaderModule shader = wgpuDeviceCreateShaderModule(
      device,
      &(WGPUShaderModuleDescriptor){
          .nextInChain = (WGPUChainedStruct *)&shader_source,
          .label = WGPU_STRING_VIEW_INIT,
      });
  if (shader == NULL) {
    fprintf(stderr, "wgpuDeviceCreateShaderModule failed\n");
    return NULL;
  }

  WGPUPipelineLayout layout = wgpuDeviceCreatePipelineLayout(
      device, &(WGPUPipelineLayoutDescriptor){.label = WGPU_STRING_VIEW_INIT});
  if (layout == NULL) {
    fprintf(stderr, "wgpuDeviceCreatePipelineLayout failed\n");
    wgpuShaderModuleRelease(shader);
    return NULL;
  }

  WGPUVertexState vertex = {
      .module = shader,
      .entryPoint = {"vs_main", 7},
  };
  WGPUPrimitiveState primitive = WGPU_PRIMITIVE_STATE_INIT;
  primitive.topology = WGPUPrimitiveTopology_TriangleList;
  primitive.frontFace = WGPUFrontFace_CCW;
  primitive.cullMode = WGPUCullMode_None;
  WGPUColorTargetState target = {
      .format = format,
      .writeMask = WGPUColorWriteMask_All,
  };
  WGPUFragmentState fragment = {
      .module = shader,
      .entryPoint = {"fs_main", 7},
      .targetCount = 1,
      .targets = &target,
  };
  WGPURenderPipeline pipeline = wgpuDeviceCreateRenderPipeline(
      device,
      &(WGPURenderPipelineDescriptor){
          .layout = layout,
          .vertex = vertex,
          .fragment = &fragment,
          .primitive = primitive,
          .multisample = WGPU_MULTISAMPLE_STATE_INIT,
      });
  if (pipeline == NULL) {
    fprintf(stderr, "wgpuDeviceCreateRenderPipeline failed\n");
  }

  wgpuPipelineLayoutRelease(layout);
  wgpuShaderModuleRelease(shader);
  return pipeline;
}

static int render_frame(WGPUSurface surface, WGPUDevice device, WGPUQueue queue,
                        WGPURenderPipeline pipeline) {
  WGPUSurfaceTexture surface_texture = WGPU_SURFACE_TEXTURE_INIT;
  wgpuSurfaceGetCurrentTexture(surface, &surface_texture);
  if ((surface_texture.status !=
           WGPUSurfaceGetCurrentTextureStatus_SuccessOptimal &&
       surface_texture.status !=
           WGPUSurfaceGetCurrentTextureStatus_SuccessSuboptimal) ||
      surface_texture.texture == NULL) {
    return surface_texture.status ==
           WGPUSurfaceGetCurrentTextureStatus_Timeout;
  }

  WGPUTextureView view = wgpuTextureCreateView(surface_texture.texture, NULL);
  WGPUCommandEncoder encoder = wgpuDeviceCreateCommandEncoder(device, NULL);
  if (view == NULL || encoder == NULL) {
    fprintf(stderr, "failed to create frame resources\n");
    if (view != NULL) {
      wgpuTextureViewRelease(view);
    }
    if (encoder != NULL) {
      wgpuCommandEncoderRelease(encoder);
    }
    wgpuTextureRelease(surface_texture.texture);
    return 0;
  }

  WGPURenderPassColorAttachment color = {
      .view = view,
      .depthSlice = WGPU_DEPTH_SLICE_UNDEFINED,
      .resolveTarget = NULL,
      .loadOp = WGPULoadOp_Clear,
      .storeOp = WGPUStoreOp_Store,
      .clearValue = {0.05, 0.05, 0.08, 1.0},
  };
  WGPURenderPassEncoder pass = wgpuCommandEncoderBeginRenderPass(
      encoder,
      &(WGPURenderPassDescriptor){
          .colorAttachmentCount = 1,
          .colorAttachments = &color,
      });
  if (pass == NULL) {
    fprintf(stderr, "wgpuCommandEncoderBeginRenderPass failed\n");
    wgpuCommandEncoderRelease(encoder);
    wgpuTextureViewRelease(view);
    wgpuTextureRelease(surface_texture.texture);
    return 0;
  }

  wgpuRenderPassEncoderSetPipeline(pass, pipeline);
  wgpuRenderPassEncoderDraw(pass, 3, 1, 0, 0);
  wgpuRenderPassEncoderEnd(pass);
  wgpuRenderPassEncoderRelease(pass);

  WGPUCommandBuffer command_buffer = wgpuCommandEncoderFinish(encoder, NULL);
  if (command_buffer == NULL) {
    fprintf(stderr, "wgpuCommandEncoderFinish failed\n");
    wgpuCommandEncoderRelease(encoder);
    wgpuTextureViewRelease(view);
    wgpuTextureRelease(surface_texture.texture);
    return 0;
  }
  wgpuQueueSubmit(queue, 1, &command_buffer);
  wgpuSurfacePresent(surface);

  wgpuCommandBufferRelease(command_buffer);
  wgpuCommandEncoderRelease(encoder);
  wgpuTextureViewRelease(view);
  wgpuTextureRelease(surface_texture.texture);
  return 1;
}

int main(void) {
  int exit_code = 1;
  Display *display = XOpenDisplay(NULL);
  if (display == NULL) {
    fprintf(stderr, "cannot open X display; check DISPLAY and X server access\n");
    return 1;
  }

  const int screen = DefaultScreen(display);
  const unsigned int width = 640;
  const unsigned int height = 480;
  Window window = XCreateSimpleWindow(
      display, RootWindow(display, screen), 100, 100, width, height, 0,
      BlackPixel(display, screen), BlackPixel(display, screen));
  if (window == 0) {
    fprintf(stderr, "XCreateSimpleWindow failed\n");
    XCloseDisplay(display);
    return 1;
  }
  XStoreName(display, window, "triangle [C + wgpu-native]");
  XSelectInput(display, window, StructureNotifyMask | KeyPressMask);
  Atom wm_delete_window = XInternAtom(display, "WM_DELETE_WINDOW", False);
  XSetWMProtocols(display, window, &wm_delete_window, 1);
  XMapWindow(display, window);

  WGPUInstance instance = wgpuCreateInstance(NULL);
  WGPUSurface surface = NULL;
  request_state_t state = {0};
  WGPUSurfaceCapabilities capabilities = WGPU_SURFACE_CAPABILITIES_INIT;
  WGPUQueue queue = NULL;
  WGPURenderPipeline pipeline = NULL;
  if (instance == NULL) {
    fprintf(stderr, "wgpuCreateInstance failed\n");
    goto cleanup;
  }

  WGPUSurfaceSourceXlibWindow source = {
      .chain = {.next = NULL, .sType = WGPUSType_SurfaceSourceXlibWindow},
      .display = display,
      .window = (uint64_t)window,
  };
  WGPUSurfaceDescriptor surface_descriptor = {
      .nextInChain = (WGPUChainedStruct *)&source,
      .label = WGPU_STRING_VIEW_INIT,
  };
  surface = wgpuInstanceCreateSurface(instance, &surface_descriptor);
  if (surface == NULL) {
    fprintf(stderr, "wgpuInstanceCreateSurface failed\n");
    goto cleanup;
  }

  wgpuInstanceRequestAdapter(
      instance,
      &(const WGPURequestAdapterOptions){.compatibleSurface = surface},
      (WGPURequestAdapterCallbackInfo){
          .mode = WGPUCallbackMode_AllowProcessEvents,
          .callback = adapter_callback,
          .userdata1 = &state,
      });
  wait_for_request(instance, &state.adapter_done);
  if (state.adapter_status != WGPURequestAdapterStatus_Success ||
      state.adapter == NULL) {
    goto cleanup;
  }

  wgpuAdapterRequestDevice(
      state.adapter, NULL,
      (WGPURequestDeviceCallbackInfo){
          .mode = WGPUCallbackMode_AllowProcessEvents,
          .callback = device_callback,
          .userdata1 = &state,
      });
  wait_for_request(instance, &state.device_done);
  if (state.device_status != WGPURequestDeviceStatus_Success ||
      state.device == NULL) {
    goto cleanup;
  }

  if (wgpuSurfaceGetCapabilities(surface, state.adapter, &capabilities) !=
          WGPUStatus_Success ||
      capabilities.formatCount == 0 || capabilities.presentModeCount == 0 ||
      capabilities.alphaModeCount == 0) {
    fprintf(stderr, "wgpuSurfaceGetCapabilities failed or returned no modes\n");
    goto cleanup;
  }

  WGPUSurfaceConfiguration configuration = WGPU_SURFACE_CONFIGURATION_INIT;
  configuration.device = state.device;
  configuration.format = capabilities.formats[0];
  configuration.width = width;
  configuration.height = height;
  configuration.presentMode = WGPUPresentMode_Fifo;
  configuration.alphaMode = capabilities.alphaModes[0];
  wgpuSurfaceConfigure(surface, &configuration);
  pipeline = create_triangle_pipeline(state.device, configuration.format);
  if (pipeline == NULL) {
    goto cleanup;
  }
  queue = wgpuDeviceGetQueue(state.device);
  if (queue == NULL) {
    fprintf(stderr, "wgpuDeviceGetQueue failed\n");
    goto cleanup;
  }

  printf("Rendering triangle. Close the window or press Escape to exit.\n");
  fflush(stdout);
  int running = 1;
  while (running) {
    while (XPending(display) > 0) {
      XEvent event;
      XNextEvent(display, &event);
      if (event.type == ClientMessage &&
          (Atom)event.xclient.data.l[0] == wm_delete_window) {
        running = 0;
      } else if (event.type == KeyPress &&
                 XLookupKeysym(&event.xkey, 0) == XK_Escape) {
        running = 0;
      }
    }
    if (!running) {
      break;
    }
    if (!render_frame(surface, state.device, queue, pipeline)) {
      goto cleanup;
    }
    wgpuInstanceProcessEvents(instance);
    const struct timespec frame_delay = {.tv_sec = 0, .tv_nsec = 16000000};
    nanosleep(&frame_delay, NULL);
  }
  exit_code = 0;

cleanup:
  if (pipeline != NULL) {
    wgpuRenderPipelineRelease(pipeline);
  }
  if (queue != NULL) {
    wgpuQueueRelease(queue);
  }
  wgpuSurfaceCapabilitiesFreeMembers(capabilities);
  if (state.device != NULL) {
    wgpuDeviceRelease(state.device);
  }
  if (state.adapter != NULL) {
    wgpuAdapterRelease(state.adapter);
  }
  if (surface != NULL) {
    wgpuSurfaceRelease(surface);
  }
  if (instance != NULL) {
    wgpuInstanceRelease(instance);
  }
  XDestroyWindow(display, window);
  XCloseDisplay(display);
  return exit_code;
}

#else
#error "triangle-c supports Windows and Linux only"
#endif
