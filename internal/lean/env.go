// Package lean runs Lean for the game: checking a finished mission, and
// serving live goals and errors while the player types.
package lean

import (
	"errors"
	"os"
	"strconv"
	"time"
)

// Env is one course pack's Lean installation: a pinned toolchain plus the
// folders holding its compiled libraries.
type Env struct {
	Dir      string // the pack folder
	Lean     string // the real lean binary, not the elan shim
	Path     string // LEAN_PATH
	MemoryMB int    // a Lean process above this is stopped
	Timeout  time.Duration
}

// memoryCap is the memory one Lean process may use, in MB; the server may use
// twice as much. VOYAGE_LEAN_MB lowers it for machines with little memory.
func memoryCap() int {
	if mb, err := strconv.Atoi(os.Getenv("VOYAGE_LEAN_MB")); err == nil && mb > 0 {
		return mb
	}
	return 6000
}

// ErrNotReady means the toolchain or the compiled libraries are missing.
var ErrNotReady = errors.New("this course pack is not set up yet: run scripts/setup.sh")
