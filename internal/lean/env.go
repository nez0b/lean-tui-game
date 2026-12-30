// Package lean runs Lean for the game: checking a finished mission, and
// serving live goals and errors while the player types.
package lean

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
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

// Resolve asks Lake once where everything is. Calling lean directly afterwards
// saves about half a second on every check.
func Resolve(ctx context.Context, dir string) (*Env, error) {
	pin, err := os.ReadFile(filepath.Join(dir, "lean-toolchain"))
	if err != nil {
		return nil, fmt.Errorf("%w (%v)", ErrNotReady, err)
	}
	// Going through the elan shim with a missing toolchain would start a large
	// download without asking, so look for it first.
	home := os.Getenv("ELAN_HOME")
	if home == "" {
		user, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		home = filepath.Join(user, ".elan")
	}
	name := strings.NewReplacer("/", "--", ":", "---").Replace(strings.TrimSpace(string(pin)))
	bin := filepath.Join(home, "toolchains", name, "bin")
	if _, err := os.Stat(filepath.Join(bin, "lean")); err != nil {
		return nil, fmt.Errorf("%w (Lean %s is not installed)", ErrNotReady, strings.TrimSpace(string(pin)))
	}
	if _, err := os.Stat(filepath.Join(dir, ".lake", "build", "lib", "lean")); err != nil {
		return nil, fmt.Errorf("%w (its libraries are not built)", ErrNotReady)
	}
	cmd := exec.CommandContext(ctx, filepath.Join(bin, "lake"), "env", "printenv", "LEAN_PATH")
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("lake env failed: %v: %s", err, strings.TrimSpace(stderr.String()))
	}
	return &Env{Dir: dir, Lean: filepath.Join(bin, "lean"), Path: strings.TrimSpace(string(out)), MemoryMB: memoryCap(), Timeout: 90 * time.Second}, nil
}

// command prepares a Lean process in its own process group, so that stopping
// it also stops anything it started.
func (e *Env) command(ctx context.Context, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, e.Lean, append([]string{"-M", strconv.Itoa(e.MemoryMB)}, args...)...)
	cmd.Dir = e.Dir
	cmd.Env = append(os.Environ(), "LEAN_PATH="+e.Path)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return killGroup(cmd.Process.Pid) }
	cmd.WaitDelay = 2 * time.Second
	return cmd
}

func killGroup(pid int) error {
	if err := syscall.Kill(-pid, syscall.SIGKILL); err != nil && !errors.Is(err, syscall.ESRCH) {
		return err
	}
	return nil
}

// groupMemoryMB sums the memory of every process in a group. Lean's own -M
// limit does not see memory used by programs that #eval runs.
func groupMemoryMB(pgid int) int {
	out, err := exec.Command("ps", "-axo", "pgid=,rss=").Output()
	if err != nil {
		return 0
	}
	total := 0
	for _, line := range strings.Split(string(out), "\n") {
		f := strings.Fields(line)
		if len(f) != 2 || f[0] != strconv.Itoa(pgid) {
			continue
		}
		kb, _ := strconv.Atoi(f[1])
		total += kb
	}
	return total / 1024
}

// guard calls stop once if the group grows past the limit, and returns when
// done is closed.
func guard(pgid, limitMB int, every time.Duration, done <-chan struct{}, stop func(mb int)) {
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		select {
		case <-done:
			return
		case <-tick.C:
			if mb := groupMemoryMB(pgid); mb > limitMB {
				stop(mb)
				return
			}
		}
	}
}
