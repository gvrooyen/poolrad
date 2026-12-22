package main

/*
#cgo pkg-config: sdl2
#include <SDL.h>
static SDL_Window *window;
static SDL_Renderer *renderer;
static SDL_Texture *texture;
static int openDisplay(int height) {
 if (SDL_Init(SDL_INIT_VIDEO)) return 0;
 SDL_Rect bounds;
 int scale = !SDL_GetDisplayUsableBounds(0,&bounds) && bounds.h >= 1000 && bounds.w >= 1280 ? 2 : 1;
 window = SDL_CreateWindow("Pool of Radiance | Phlan", SDL_WINDOWPOS_CENTERED, SDL_WINDOWPOS_CENTERED, 640*scale,height*scale,SDL_WINDOW_RESIZABLE);
 if (!window) return 0;
 renderer = SDL_CreateRenderer(window,-1,0);
 if (!renderer) return 0;
 SDL_RenderSetLogicalSize(renderer,640,height);
 texture=SDL_CreateTexture(renderer,SDL_PIXELFORMAT_RGBA32,SDL_TEXTUREACCESS_STREAMING,640,height);
 return texture != NULL;
}
static void present(void) {
 SDL_RenderClear(renderer);
 SDL_RenderCopy(renderer,texture,NULL,NULL);
 SDL_RenderPresent(renderer);
}
static void upload(void *pixels) { SDL_UpdateTexture(texture,NULL,pixels,640*4); }
// Reveal the text window without consuming the player's next command.
static void reveal(int row, int col, int height) {
 SDL_RenderClear(renderer);
 SDL_RenderCopy(renderer,texture,NULL,NULL);
 int y = row*height/25, bottom = (row+1)*height/25;
 SDL_Rect masks[] = {{col*16,y,624-col*16,bottom-y}, {16,bottom,608,23*height/25-bottom}, {0,24*height/25,640,height/25}};
 SDL_RenderFillRects(renderer,masks,3);
 SDL_RenderPresent(renderer);
}
static int event(int timeout) {
 SDL_Event e;
 if (!SDL_WaitEventTimeout(&e,timeout)) return 0;
 if (e.type==SDL_QUIT) return SDLK_ESCAPE;
 if (e.type==SDL_WINDOWEVENT) present();
 if (e.type==SDL_KEYDOWN) {
   if ((e.key.keysym.mod & KMOD_CTRL) && e.key.keysym.sym==SDLK_s) return e.key.repeat ? -1 : -4;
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
	"flag"
	"fmt"
	"os"
	"runtime"
	"time"
	"unsafe"
)

func interactive(g *game) string {
	img := g.render()
	C.upload(unsafe.Pointer(&img.Pix[0]))
	if g.printing && g.sheet == nil && g.fight == nil && g.ending == nil {
		rows := lines(g.text, 37)
		if len(rows) <= 6 {
		printText:
			for i, row := range rows {
				for col := 0; col < len(row); col += 3 {
					C.SDL_PumpEvents()
					if C.SDL_HasEvent(C.SDL_KEYDOWN) != 0 || C.SDL_HasEvent(C.SDL_QUIT) != 0 {
						break printText
					}
					C.reveal(C.int(17+i), C.int(1+col), C.int(img.Rect.Dy()))
					time.Sleep(21 * time.Millisecond)
				}
			}
		}
	}
	g.printing = false
	C.present()
	wait := -1
	switch g.mode {
	case "step", "swing", "effect", "flight":
		wait = map[string]int{"step": 70, "swing": 100, "effect": 70, "flight": 35}[g.mode]
	case "auto":
		wait = 0 // Poll for Quick off without pausing on the previous turn's log.
	case "result", "fall":
		// Match observed DOSBox combat pacing at the default speed of four.
		wait = g.speed * 55
	case "delay":
		wait = 200
	case "ending":
		wait = g.ending.delay
	}
	frames := 0
	if wait < 0 {
		frames, wait = g.pictureTimer()
	}
	for {
		key := C.event(C.int(wait))
		switch key {
		case -4:
			if speakerMuted {
				playSound(1)
			} else {
				playSound(0)
			}
		case -2:
			return "alt-q"
		case -3:
			return "alt-m"
		case 0:
			if frames > 1 {
				g.picFrame = (g.picFrame + 1) % frames
				img = g.render()
				C.upload(unsafe.Pointer(&img.Pix[0]))
				C.present()
				frames, wait = g.pictureTimer()
				continue
			}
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
		case C.SDLK_F2:
			return "f2"
		case C.SDLK_F3:
			return "f3"
		case C.SDLK_F4:
			return "f4"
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
	now := time.Now()
	// DOS int 21h/2Ch returns hour:minute in CX and second:hundredth in DX.
	seed := flag.Int64("seed", int64(now.Second()<<24|now.Nanosecond()/10000000<<16|now.Hour()<<8|now.Minute()), "initial DOS random state (defaults to the clock)")
	square := flag.Bool("square-pixels", false, "display the original 320x200 proportions without CRT correction")
	data := flag.String("data", "data", "directory containing the DOS game files")
	flag.Parse()
	var err error
	library, err = openStore(*data)
	if err != nil {
		fmt.Fprintln(os.Stderr, "Game data:", err, "(use -data to select your DOS installation)")
		os.Exit(1)
	}
	g := newGame(*seed, interactive)
	g.squarePixels = *square
	height := 480
	if g.squarePixels {
		height = 400
	}
	if C.openDisplay(C.int(height)) == 0 {
		fmt.Fprintln(os.Stderr, C.GoString(C.SDL_GetError()))
		os.Exit(1)
	}
	defer C.SDL_Quit()
	if openSound() {
		defer closeSound()
	}
	g.play()
}
