package cli

import (
	"errors"
	"flag"
	"testing"
)

func TestCLIFlagsHelp(t *testing.T) {
	// Calling Run with -h should return flag.ErrHelp
	err := Run([]string{"-h"})
	if err == nil || !errors.Is(err, flag.ErrHelp) {
		t.Fatalf("expected flag.ErrHelp when -h is passed, got: %v", err)
	}
}

func TestCLIBadFlag(t *testing.T) {
	err := Run([]string{"--invalid-flag-12345"})
	if err == nil {
		t.Fatal("expected error on unknown flag")
	}
}
