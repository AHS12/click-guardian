package main

import (
	"os/exec"
	"strings"
	"testing"
)

// Go's crypto packages come with a 32 MB buffer that Windows may bring into memory. See
// third_party/README.md.
func TestNoCrypto(t *testing.T) {
	cmd := exec.Command("go", "list", "-deps", ".")
	cmd.Env = append(cmd.Environ(), "GOOS=windows", "GOARCH=amd64")
	out, err := cmd.Output()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range strings.Fields(string(out)) {
		if p == "crypto/internal/fips140/drbg" {
			t.Error("the background program for Windows has Go's crypto packages in it")
		}
	}
}
