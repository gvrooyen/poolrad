package engine

import (
	"encoding/binary"
	"hash/crc32"
	"testing"
	"time"
)

func TestSoundDivisors(t *testing.T) {
	// Independent FF/FE sequence decode of the installed DOS PC table
	// (file offset 0x2fab, pointers relative to 0x2ba0), one LE int32
	// per tick including -1 for every tick with the gate off.
	for i, want := range []uint32{
		0x98addcd8, 0x05315c7e, 0xea08d761, 0x3212e707, 0x55f56b53,
		0xfc37c675, 0xc607fe30, 0xb5092792, 0x65d21428, 0x71bf63fc, 0xb7bdff39,
	} {
		var data []byte
		for _, d := range soundDivisors(i + 2) {
			data = binary.LittleEndian.AppendUint32(data, uint32(d))
		}
		if got := crc32.ChecksumIEEE(data); got != want {
			t.Errorf("effect %d: divisor checksum %08x, want %08x", i+2, got, want)
		}
	}
}

func TestSpeakerPCM(t *testing.T) {
	pcm := speakerPCM(soundDivisors(10))
	if len(pcm) != 9*5041*48000/1193182 {
		t.Fatalf("footstep: %d samples", len(pcm))
	}
	for i, sample := range pcm {
		switch {
		case i >= 8*5041*48000/1193182:
			if sample != 0 {
				t.Fatalf("gate still on at sample %d", i)
			}
		case i*1193182 < 32768*48000:
			if sample <= 0 {
				t.Fatalf("initial half-cycle cut short at sample %d", i)
			}
		case (i-1)*1193182 < 32768*48000 && sample >= 0:
			t.Fatal("missing first falling edge")
		}
	}
}

func TestSoundQueue(t *testing.T) {
	playSound(8) // safe even before SDL initialization
	stopSound()
	t.Setenv("SDL_AUDIODRIVER", "dummy")
	if !openSound() {
		t.Fatal("cannot open dummy audio device")
	}
	defer closeSound()
	defer playSound(1)
	playSound(0)
	playSound(8)
	if queuedSoundBytes() != 0 {
		t.Fatal("muted effect was queued")
	}
	playSound(1)
	playSound(8)
	initial := queuedSoundBytes()
	if initial == 0 {
		t.Fatal("no samples queued")
	}
	deadline := time.Now().Add(time.Second)
	for queuedSoundBytes() == initial {
		if time.Now().After(deadline) {
			t.Fatal("dummy audio device did not consume samples")
		}
		time.Sleep(time.Millisecond)
	}
	playSound(7)
	if queuedSoundBytes() > (20*5041*48000/1193182)*2 {
		t.Fatal("transient effect did not replace previous queue")
	}
	playSound(255)
	if queuedSoundBytes() != 0 {
		t.Fatal("stop did not clear queue")
	}
}
