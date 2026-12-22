package engine

/*
#cgo pkg-config: sdl2
#include <SDL.h>
*/
import "C"
import (
	"math"
	"unsafe"
)

const (
	speakerRate = 48000
	pitClock    = 1193182
	soundTick   = 5041 // PIT channel 0 clocks per driver interrupt
)

// Like the display, the speaker belongs to the game loop. SDL_Quit closes it.
var speaker C.SDL_AudioDeviceID
var speakerMuted bool

func openSound() bool {
	if speaker != 0 {
		return true
	}
	if C.SDL_InitSubSystem(C.SDL_INIT_AUDIO) != 0 {
		return false
	}
	spec := C.SDL_AudioSpec{freq: speakerRate, format: C.AUDIO_S16SYS, channels: 1, samples: 512}
	speaker = C.SDL_OpenAudioDevice(nil, 0, &spec, nil, 0)
	if speaker == 0 {
		C.SDL_QuitSubSystem(C.SDL_INIT_AUDIO)
		return false
	}
	C.SDL_PauseAudioDevice(speaker, 0)
	return true
}

func closeSound() {
	if speaker != 0 {
		C.SDL_CloseAudioDevice(speaker)
		C.SDL_QuitSubSystem(C.SDL_INIT_AUDIO)
		speaker = 0
	}
}

func stopSound() {
	if speaker != 0 {
		C.SDL_ClearQueuedAudio(speaker)
	}
}

func queuedSoundBytes() int {
	return int(C.SDL_GetQueuedAudioSize(speaker))
}

func playSound(id int) {
	switch id {
	case 0, 255:
		stopSound()
		if id == 0 {
			speakerMuted = true
		}
		return
	case 1:
		speakerMuted = false
		return
	}
	if speaker == 0 || speakerMuted {
		return
	}
	ticks := soundDivisors(id)
	if len(ticks) == 0 {
		return
	}
	// Transient calls stop after about two BIOS ticks. 9 and 10 already
	// finish sooner; 11 also has a resident (full-length) spell call.
	if id == 7 {
		ticks = ticks[:20]
	}
	pcm := speakerPCM(ticks)
	stopSound() // one physical speaker, no mixing; SDL copies the samples
	C.SDL_QueueAudio(speaker, unsafe.Pointer(&pcm[0]), C.Uint32(len(pcm)*2))
}

// Recreate the driver's two modulation tables without shipping game data.
// The sine peaks clip to ±126. Noise is the low byte of DOS MS rand().
var speakerSine [256]int8
var speakerNoise [512]int8

func init() {
	for i := range speakerSine {
		speakerSine[i] = int8(max(-126, min(126, int(127*math.Sin(float64(i)*math.Pi/128)))))
	}
	seed := uint32(1)
	for i := range speakerNoise {
		seed = seed*214013 + 2531011
		speakerNoise[i] = int8(seed >> 16)
	}
}

// Direct translations of the PC-speaker sequences used by DOS gameplay.
// Each tick outputs the pitch computed BEFORE fetching the next command,
// but uses the new gate immediately. -1 is off; 0 encodes a 65536 count.
func soundDivisors(id int) []int {
	var ticks []int
	var base, out, phase, increment, depth int
	wave := speakerNoise[:]
	silent := false
	run := func(count, slide int) {
		for range count {
			if silent {
				ticks = append(ticks, -1)
			} else {
				ticks = append(ticks, out)
			}
			base += slide
			phase = (phase + increment) % (len(wave) * 16)
			out = (base + (int(wave[phase>>4]) * depth >> 8)) & 0xffff
		}
	}
	switch id {
	case 2:
		wave = speakerSine[:]
		base, increment, depth = 5000, 78, 500
		for range 40 {
			run(2, 0)
			run(1, -595)
			run(2, 0)
			run(1, 500)
		}
	case 3:
		base, increment, depth = 4300, 411, 1600
		run(30, 10)
		base, depth = 1300, 900
		run(5, 80)
	case 4:
		base = 6523
		for range 10 {
			run(20, -45)
			run(1, 500)
		}
	case 5:
		base, increment, depth = 12000, 16, 10000
		for range 44 {
			run(2, -3600)
			run(2, 3720)
		}
	case 6:
		base = 6200
		for range 5 {
			run(6, 0)
			for range 12 {
				run(1, -930)
				run(1, 900)
			}
		}
	case 7:
		base, increment, depth = 6000, 16, 2600
		run(30, -160)
		run(35, 70)
	case 8:
		base = 16308
		for range 30 {
			run(12, -452)
			run(8, 631)
		}
	case 9:
		base = 4000
		run(5, 0)
		base = 1000
		run(4, 0)
	case 10:
		base, increment, depth = 14000, 123, 6000
		run(8, 200)
	case 11:
		base, increment, depth = 30000, 16, 10000
		run(28, 0)
		silent = true
		run(12, 0)
		silent = false
		base, depth = 4100, 2200
		run(300, 16)
	case 12:
		wave = speakerSine[:]
		base, increment, depth = 3300, 256, 1000
		run(30, -20)
	default:
		return nil
	}
	return append(ticks, -1)
}

// PIT channel 2, mode 3. A rising gate starts high. A new divisor takes
// effect only at the next half-cycle, so the initial 0 lasts ~27 ms.
func speakerPCM(ticks []int) []int16 {
	pcm := make([]int16, int64(len(ticks))*soundTick*speakerRate/pitClock)
	var level int16
	var edge int64
	for i, divisor := range ticks {
		if divisor < 0 {
			level = 0
			continue
		}
		if divisor == 0 {
			divisor = 65536
		}
		start := int64(i) * soundTick
		if level == 0 {
			level = 6000
			edge = start + int64(divisor+1)/2
		}
		for j := start * speakerRate / pitClock; j < (start+soundTick)*speakerRate/pitClock; j++ {
			for j*pitClock >= edge*speakerRate {
				level = -level
				edge += int64(divisor / 2)
				if level > 0 && divisor%2 != 0 {
					edge++
				}
			}
			pcm[j] = level
		}
	}
	return pcm
}
