package engine

import (
	"fmt"
	"os"
	"testing"

	"pool/internal/assets"
)

func TestMain(m *testing.M) {
	dir := os.Getenv("PHLAN_DATA")
	if dir == "" {
		// go test runs in the package directory, two levels below the root.
		dir = "../../data"
	}
	var err error
	library, err = assets.Open(dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, err, "(set PHLAN_DATA to the DOS installation)")
		os.Exit(1)
	}
	os.Exit(m.Run())
}
