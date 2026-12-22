package main

import (
	"fmt"
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	dir := os.Getenv("PHLAN_DATA")
	if dir == "" {
		dir = "data"
	}
	var err error
	library, err = openStore(dir)
	if err != nil {
		fmt.Fprintln(os.Stderr, err, "(set PHLAN_DATA to the DOS installation)")
		os.Exit(1)
	}
	os.Exit(m.Run())
}
