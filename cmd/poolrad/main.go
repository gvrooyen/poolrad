// Command poolrad runs the Go engine against a local DOS installation.
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"pool/internal/engine"
)

func main() {
	data := flag.String("data", "data", "directory containing the DOS game files")
	seed := flag.Int64("seed", clockSeed(time.Now()), "initial DOS random state (defaults to the clock)")
	square := flag.Bool("square-pixels", false, "display the original 320x200 proportions without CRT correction")
	flag.Parse()

	if err := engine.Run(*data, *seed, *square); err != nil {
		fmt.Fprintln(os.Stderr, "poolrad:", err)
		os.Exit(1)
	}
}

// DOS interrupt 21h/2Ch packs hour:minute in CX and second:hundredth in DX.
func clockSeed(now time.Time) int64 {
	cx := now.Hour()<<8 | now.Minute()
	dx := now.Second()<<8 | now.Nanosecond()/10_000_000
	return int64(dx<<16 | cx)
}
