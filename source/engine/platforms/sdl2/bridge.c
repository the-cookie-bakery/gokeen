#include "bridge.h"

#include <SDL_vulkan.h>
#include <vulkan/vulkan.h>
#include <string.h>
#include <stdlib.h>

static SDL_Window *captured_window;
static SDL_AudioDeviceID audio_device;
static int sdl_active;
static SDL_Cursor *gk_arrow_cursor_ptr;
static void gk_audio_close_impl(void) {
    if (audio_device) {
        SDL_ClearQueuedAudio(audio_device);
        SDL_CloseAudioDevice(audio_device);
        audio_device = 0;
    }
}
static void gk_release_mouse_impl(SDL_Window *window);
static void gk_force_cursor_visible(void) {
    SDL_SetRelativeMouseMode(SDL_FALSE);
    if (!gk_arrow_cursor_ptr) {
        gk_arrow_cursor_ptr = SDL_CreateSystemCursor(SDL_SYSTEM_CURSOR_ARROW);
    }
    if (gk_arrow_cursor_ptr) {
        SDL_SetCursor(gk_arrow_cursor_ptr);
    }
    SDL_ShowCursor(SDL_ENABLE);
    SDL_PumpEvents();
}
static void gk_atexit_handler(void) {
    if (!sdl_active) return;
    if (captured_window) {
        gk_release_mouse_impl(captured_window);
    }
    gk_force_cursor_visible();
}

int gk_init(void) {
    if (SDL_Init(SDL_INIT_VIDEO | SDL_INIT_EVENTS | SDL_INIT_GAMECONTROLLER | SDL_INIT_AUDIO) != 0) {
        return -1;
    }
    sdl_active = 1;
    SDL_StartTextInput();
    atexit(gk_atexit_handler);
    return 0;
}

const char *gk_error(void) {
    return SDL_GetError();
}

SDL_Window *gk_create_window(const char *title, int width, int height, int fullscreen) {
    Uint32 flags = SDL_WINDOW_VULKAN | SDL_WINDOW_RESIZABLE | SDL_WINDOW_ALLOW_HIGHDPI;
    if (fullscreen) {
        flags |= SDL_WINDOW_FULLSCREEN_DESKTOP;
    }
    return SDL_CreateWindow(title, SDL_WINDOWPOS_CENTERED, SDL_WINDOWPOS_CENTERED, width, height, flags);
}

void gk_destroy_window(SDL_Window *window) {
    if (window) {
        if (captured_window == window) {
            gk_release_mouse_impl(window);
            captured_window = NULL;
        }
        // Always disarm relative mode/cursor hiding before the window goes
        // away, even if capture state was somehow lost.
        SDL_SetRelativeMouseMode(SDL_FALSE);
        SDL_ShowCursor(SDL_ENABLE);
        SDL_DestroyWindow(window);
        if (gk_arrow_cursor_ptr) {
            SDL_SetCursor(gk_arrow_cursor_ptr);
        }
        SDL_PumpEvents();
    }
}

void gk_quit(void) {
    gk_audio_close_impl();
    if (captured_window) {
        gk_release_mouse_impl(captured_window);
        captured_window = NULL;
    }
    gk_force_cursor_visible();
    sdl_active = 0;
    SDL_Quit();
}

// gk_restore_cursor forcibly leaves relative mouse mode, releases grabs and
// restores the arrow cursor. Safe to call from any exit path.
void gk_restore_cursor(void) {
    if (!sdl_active) return;
    if (captured_window) {
        gk_release_mouse_impl(captured_window);
        captured_window = NULL;
    } else {
        gk_force_cursor_visible();
    }
}

int gk_audio_open(int sample_rate, int channels) {
    if (audio_device) {
        return 0;
    }
    SDL_AudioSpec want;
    SDL_AudioSpec have;
    memset(&want, 0, sizeof(want));
    memset(&have, 0, sizeof(have));
    want.freq = sample_rate;
    want.format = AUDIO_S16SYS;
    want.channels = (Uint8)channels;
    want.samples = 1024;
    want.callback = NULL;
    audio_device = SDL_OpenAudioDevice(NULL, 0, &want, &have, 0);
    if (!audio_device) {
        return -1;
    }
    SDL_PauseAudioDevice(audio_device, 0);
    return 0;
}

void gk_audio_close(void) {
    gk_audio_close_impl();
}

int gk_audio_queue(const uint8_t *data, int len) {
    if (!audio_device || !data || len <= 0) {
        return -1;
    }
    return SDL_QueueAudio(audio_device, data, (Uint32)len) == 0 ? 0 : -1;
}

unsigned int gk_audio_queued(void) {
    if (!audio_device) {
        return 0;
    }
    return (unsigned int)SDL_GetQueuedAudioSize(audio_device);
}

void gk_audio_clear(void) {
    if (audio_device) {
        SDL_ClearQueuedAudio(audio_device);
    }
}

void gk_audio_pause(int pause) {
    if (audio_device) {
        SDL_PauseAudioDevice(audio_device, pause ? 1 : 0);
    }
}

int gk_poll(GKEvent *out) {
    SDL_Event event;
    while (SDL_PollEvent(&event)) {
        memset(out, 0, sizeof(*out));
        switch (event.type) {
        case SDL_QUIT:
            out->type = 1;
            return 1;
        case SDL_KEYDOWN:
        case SDL_KEYUP:
            out->type = 2;
            out->key = event.key.keysym.sym;
            out->scancode = event.key.keysym.scancode;
            out->action = event.key.state == SDL_PRESSED ? 1 : 0;
            out->mod = event.key.keysym.mod;
            return 1;
        case SDL_MOUSEMOTION:
            out->type = 3;
            out->mouse_x = event.motion.x;
            out->mouse_y = event.motion.y;
            out->mouse_dx = event.motion.xrel;
            out->mouse_dy = event.motion.yrel;
            return 1;
        case SDL_MOUSEBUTTONDOWN:
        case SDL_MOUSEBUTTONUP:
            out->type = 4;
            out->button = event.button.button;
            out->action = event.button.state == SDL_PRESSED ? 1 : 0;
            out->mouse_x = event.button.x;
            out->mouse_y = event.button.y;
            return 1;
        case SDL_MOUSEWHEEL:
            out->type = 5;
            out->mouse_dx = event.wheel.x;
            out->mouse_dy = event.wheel.y;
            return 1;
        case SDL_WINDOWEVENT:
            if (event.window.event == SDL_WINDOWEVENT_SIZE_CHANGED || event.window.event == SDL_WINDOWEVENT_RESIZED) {
                out->type = 6;
                out->width = event.window.data1;
                out->height = event.window.data2;
                return 1;
            }
            break;
        case SDL_TEXTINPUT: {
            out->type = 7;
            size_t len = strlen(event.text.text);
            if (len >= sizeof(out->text)) {
                len = sizeof(out->text) - 1;
            }
            memcpy(out->text, event.text.text, len);
            out->text[len] = '\0';
            return 1;
        }
        default:
            break;
        }
    }
    return 0;
}

int gk_vulkan_extensions(SDL_Window *window, unsigned int *count, const char **out) {
    return SDL_Vulkan_GetInstanceExtensions(window, count, out) ? 0 : -1;
}

int gk_create_surface(SDL_Window *window, uint64_t instance, void **surface) {
    VkSurfaceKHR out = VK_NULL_HANDLE;
    if (!SDL_Vulkan_CreateSurface(window, (VkInstance)(uintptr_t)instance, &out)) {
        return -1;
    }
    *surface = (void *)out;
    return 0;
}

void gk_window_size(SDL_Window *window, int *width, int *height) {
    SDL_GetWindowSize(window, width, height);
}

int gk_set_relative_mouse(SDL_Window *window, int enabled) {
    return SDL_SetRelativeMouseMode(enabled ? SDL_TRUE : SDL_FALSE);
}

void gk_set_title(SDL_Window *window, const char *title) {
    SDL_SetWindowTitle(window, title);
}

void gk_show_cursor(int show) {
    SDL_ShowCursor(show ? SDL_ENABLE : SDL_DISABLE);
    SDL_PumpEvents();
}

// gk_safe_pointer_area returns a window-local rectangle that lies wholly on
// one monitor (the display with the largest overlap with the window). Pointer
// position/confine logic uses this instead of the window centre because SDL
// centres windows on the whole X screen, which on multi-monitor desktops puts
// the centre exactly on a monitor boundary. Input-sharing servers such as
// Deskflow/Barrier treat touching that boundary as a request to switch to the
// neighbouring machine, which looks like a lost/broken local mouse.
static int gk_safe_pointer_area(SDL_Window *window, SDL_Rect *local) {
    if (!window || !local) return 0;
    int wx = 0, wy = 0, ww = 0, wh = 0;
    SDL_GetWindowPosition(window, &wx, &wy);
    SDL_GetWindowSize(window, &ww, &wh);
    if (ww <= 0 || wh <= 0) return 0;
    int best = -1;
    long long best_area = 0;
    SDL_Rect best_rect = {0, 0, ww, wh};
    int displays = SDL_GetNumVideoDisplays();
    for (int i = 0; i < displays; i++) {
        SDL_Rect b;
        if (SDL_GetDisplayBounds(i, &b) != 0) continue;
        int x0 = wx > b.x ? wx : b.x;
        int y0 = wy > b.y ? wy : b.y;
        int x1 = (wx + ww) < (b.x + b.w) ? (wx + ww) : (b.x + b.w);
        int y1 = (wy + wh) < (b.y + b.h) ? (wy + wh) : (b.y + b.h);
        if (x1 <= x0 || y1 <= y0) continue;
        long long area = (long long)(x1 - x0) * (long long)(y1 - y0);
        if (area > best_area) {
            best_area = area;
            best = i;
            best_rect.x = x0 - wx;
            best_rect.y = y0 - wy;
            best_rect.w = x1 - x0;
            best_rect.h = y1 - y0;
        }
    }
    if (best < 0) {
        best_rect.x = 0;
        best_rect.y = 0;
        best_rect.w = ww;
        best_rect.h = wh;
    }
    // Keep a margin from the monitor edge so a tiny warp or relative motion
    // cannot cross onto the next machine before the grab takes effect.
    int mx = best_rect.w / 5;
    int my = best_rect.h / 5;
    if (mx > 64) mx = 64;
    if (my > 64) my = 64;
    if (mx < 1) mx = 1;
    if (my < 1) my = 1;
    if (best_rect.w - 2 * mx > 16) {
        best_rect.x += mx;
        best_rect.w -= 2 * mx;
    }
    if (best_rect.h - 2 * my > 16) {
        best_rect.y += my;
        best_rect.h -= 2 * my;
    }
    *local = best_rect;
    return 1;
}

static void gk_center_pointer(SDL_Window *window) {
    if (!window) return;
    SDL_Rect area;
    if (!gk_safe_pointer_area(window, &area)) return;
    int wx = 0, wy = 0;
    SDL_GetWindowPosition(window, &wx, &wy);
    int lx = area.x + area.w / 2;
    int ly = area.y + area.h / 2;
#if SDL_VERSION_ATLEAST(2, 0, 4)
    SDL_WarpMouseGlobal(wx + lx, wy + ly);
#else
    SDL_WarpMouseInWindow(window, lx, ly);
#endif
    SDL_PumpEvents();
}

static void gk_confine_pointer(SDL_Window *window, int confine) {
#if SDL_VERSION_ATLEAST(2, 0, 18)
    if (!window) return;
    if (confine) {
        SDL_Rect area;
        if (gk_safe_pointer_area(window, &area)) {
            SDL_SetWindowMouseRect(window, &area);
        }
    } else {
        SDL_SetWindowMouseRect(window, NULL);
    }
#else
    (void)window;
    (void)confine;
#endif
}

void gk_capture_mouse(SDL_Window *window) {
    if (!window) return;
    captured_window = window;
    // Park the pointer inside the game window and confine it there before
    // engaging relative mode. Input-sharing tools such as Deskflow/Barrier
    // switch screens when the pointer reaches a monitor edge; leaving the
    // pointer parked off-centre (or on another monitor) can strand the local
    // desktop on a remote screen after the game exits.
    SDL_SetRelativeMouseMode(SDL_FALSE);
    gk_center_pointer(window);
    gk_confine_pointer(window, 1);
    SDL_SetRelativeMouseMode(SDL_TRUE);
    SDL_PumpEvents();
}

static void gk_release_mouse_impl(SDL_Window *window) {
    // Recenter while the pointer is still confined, then release the grab and
    // confine rect, then recenter again. Both the input-sharing server and the
    // SDL cursor therefore observe the pointer well inside the local window.
    gk_center_pointer(window);
    SDL_SetRelativeMouseMode(SDL_FALSE);
    if (window) {
        SDL_SetWindowGrab(window, SDL_FALSE);
#if SDL_VERSION_ATLEAST(2, 0, 16)
        SDL_SetWindowMouseGrab(window, SDL_FALSE);
#endif
        gk_confine_pointer(window, 0);
        gk_center_pointer(window);
    }
    if (!gk_arrow_cursor_ptr) {
        gk_arrow_cursor_ptr = SDL_CreateSystemCursor(SDL_SYSTEM_CURSOR_ARROW);
    }
    if (gk_arrow_cursor_ptr) {
        SDL_SetCursor(gk_arrow_cursor_ptr);
    }
    SDL_ShowCursor(SDL_ENABLE);
    SDL_PumpEvents();
    gk_center_pointer(window);
}

void gk_release_mouse(SDL_Window *window) {
    gk_release_mouse_impl(window);
    if (captured_window == window) {
        captured_window = NULL;
    }
}
