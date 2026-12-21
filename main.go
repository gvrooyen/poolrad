package main

/*
#cgo pkg-config: sdl2
#include <SDL.h>
static SDL_Window *window;
static SDL_Renderer *renderer;
static SDL_Texture *texture;
static int openDisplay(void) {
 if (SDL_Init(SDL_INIT_VIDEO)) return 0;
 SDL_Rect bounds;
 int scale = !SDL_GetDisplayUsableBounds(0,&bounds) && bounds.h >= 1000 && bounds.w >= 1280 ? 2 : 1;
 window = SDL_CreateWindow("Pool of Radiance | Phlan", SDL_WINDOWPOS_CENTERED, SDL_WINDOWPOS_CENTERED, 640*scale,480*scale,SDL_WINDOW_RESIZABLE);
 if (!window) return 0;
 renderer = SDL_CreateRenderer(window,-1,0);
 if (!renderer) return 0;
 SDL_RenderSetLogicalSize(renderer,640,480);
 texture=SDL_CreateTexture(renderer,SDL_PIXELFORMAT_RGBA32,SDL_TEXTUREACCESS_STREAMING,640,480);
 return texture != NULL;
}
static void present(void) {
 SDL_RenderClear(renderer);
 SDL_RenderCopy(renderer,texture,NULL,NULL);
 SDL_RenderPresent(renderer);
}
static void display(void *pixels) { SDL_UpdateTexture(texture,NULL,pixels,640*4); present(); }
static int event(int timeout) {
 SDL_Event e;
 if (!SDL_WaitEventTimeout(&e,timeout)) return 0;
 if (e.type==SDL_QUIT) return SDLK_ESCAPE;
 if (e.type==SDL_WINDOWEVENT) present();
 if (e.type==SDL_KEYDOWN) {
   if (e.key.keysym.mod & KMOD_ALT) {
     if (e.key.keysym.sym==SDLK_q) return -2;
     if (e.key.keysym.sym==SDLK_m) return -3;
   }
   return e.key.keysym.sym;
 }
 return -1;
}
*/
import "C"
import (
	"fmt"
	"os"
	"runtime"
	"time"
	"unsafe"
)

func interactive(g *game) string {
	img := g.render()
	C.display(unsafe.Pointer(&img.Pix[0]))
	wait := -1
	switch g.mode {
	case "step", "swing", "effect", "flight":
		wait = map[string]int{"step": 90, "swing": 120, "effect": 70, "flight": 35}[g.mode]
	case "auto", "fall":
		wait = g.speed * 225
	case "delay":
		wait = 200
	case "ending":
		wait = g.ending.delay
	}
	for {
		key := C.event(C.int(wait))
		switch key {
		case -2:
			return "alt-q"
		case -3:
			return "alt-m"
		case 0:
			return ""
		case C.SDLK_ESCAPE:
			C.SDL_Quit()
			os.Exit(0)
		case C.SDLK_RETURN, C.SDLK_KP_ENTER:
			return "enter"
		case C.SDLK_UP:
			return "up"
		case C.SDLK_DOWN:
			return "down"
		case C.SDLK_LEFT:
			return "left"
		case C.SDLK_RIGHT:
			return "right"
		case C.SDLK_F5:
			return "f5"
		case C.SDLK_F9:
			return "f9"
		case C.SDLK_BACKSPACE:
			return "backspace"
		default:
			if key >= C.SDLK_KP_1 && key <= C.SDLK_KP_9 {
				return string(rune('1' + key - C.SDLK_KP_1))
			}
			if key >= 32 && key < 127 {
				return string(rune(key))
			}
		}
	}
}
func main() {
	runtime.LockOSThread()
	g := newGame(time.Now().UnixNano(), interactive)
	if len(record("ecl", 3, 0)) < 22 || len(record("8x8d", 1, 201)) < 65*8 {
		fmt.Fprintln(os.Stderr, "Run from the game data directory with the DAX archives and items.")
		os.Exit(1)
	}
	if C.openDisplay() == 0 {
		fmt.Fprintln(os.Stderr, C.GoString(C.SDL_GetError()))
		os.Exit(1)
	}
	defer C.SDL_Quit()
	g.play()
}
