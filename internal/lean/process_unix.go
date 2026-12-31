//go:build !js

package lean

import (
	"bytes"
	"context"
	"encoding/json"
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

// Start launches a language server for this pack.
func (e *Env) Start(ctx context.Context) (*Server, error) {
	return start(ctx, e.command(context.Background(), "--server"), 2*e.MemoryMB)
}

func start(ctx context.Context, cmd *exec.Cmd, limitMB int) (*Server, error) {
	in, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	kill := func() { _ = killGroup(cmd.Process.Pid) }
	s, err := connect(ctx, in, out, cmd.Wait, kill, func(s *Server) {
		guard(cmd.Process.Pid, limitMB, 2*time.Second, s.done, func(mb int) {
			s.fail(fmt.Errorf("the live goal engine was using %.1f GB of memory, so I stopped it", float64(mb)/1024))
			kill()
		})
	})
	if err != nil {
		return nil, err
	}
	s.pid = cmd.Process.Pid
	return s, nil
}

// PID is the server's process, which leads its own process group.
func (s *Server) PID() int { return s.pid }

func (e *Env) compile(ctx context.Context, source string) compiled {
	out, stderr, code, stopped := e.run(ctx, source, "--json")
	c := compiled{failed: code != 0, stopped: stopped}
	var extra []string
	for _, line := range strings.Split(out, "\n") {
		if line == "" {
			continue
		}
		var m struct {
			Severity string `json:"severity"`
			Data     string `json:"data"`
			Kind     string `json:"kind"`
			Pos      struct{ Line, Column int }
			EndPos   *struct{ Line, Column int }
		}
		if json.Unmarshal([]byte(line), &m) != nil || m.Severity == "" {
			extra = append(extra, line) // printed by the player's own program
			continue
		}
		d := Diagnostic{Start: Pos{m.Pos.Line - 1, m.Pos.Column}, Message: m.Data, Kind: m.Kind}
		d.End = d.Start
		if m.EndPos != nil {
			d.End = Pos{m.EndPos.Line - 1, m.EndPos.Column}
		}
		switch m.Severity {
		case "error":
			d.Severity = Error
		case "warning":
			d.Severity = Warning
		default:
			d.Severity = Info
		}
		c.note(d)
	}
	if stderr != "" {
		extra = append(extra, stderr)
	}
	c.extra = strings.TrimSpace(strings.Join(extra, "\n"))
	return c
}

func (e *Env) runProgram(ctx context.Context, source string) (out string, code int, stopped string) {
	stdout, stderr, code, stopped := e.run(ctx, source, "--run")
	if code != 0 {
		stdout += stderr
	}
	return stdout, code, stopped
}

// maxOutput keeps a program that prints forever from filling memory.
const maxOutput = 4 << 20

type limitedBuffer struct{ bytes.Buffer }

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if room := maxOutput - b.Len(); room > 0 {
		b.Buffer.Write(p[:min(room, len(p))])
	}
	return len(p), nil
}

// run compiles source from a throwaway folder, under a time and memory limit.
func (e *Env) run(ctx context.Context, source, mode string) (stdout, stderr string, code int, stopped string) {
	dir, err := os.MkdirTemp("", "voyage-")
	if err != nil {
		return "", "", 1, err.Error()
	}
	defer os.RemoveAll(dir)
	file := filepath.Join(dir, "Mission.lean")
	if err := os.WriteFile(file, []byte(source), 0o600); err != nil {
		return "", "", 1, err.Error()
	}
	ctx, cancel := context.WithTimeout(ctx, e.Timeout)
	defer cancel()
	cmd := e.command(ctx, "--root="+dir, mode, file)
	var outBuf, errBuf limitedBuffer
	cmd.Stdout, cmd.Stderr = &outBuf, &errBuf
	if err := cmd.Start(); err != nil {
		return "", "", 1, err.Error()
	}
	done, tooBig := make(chan struct{}), make(chan int, 1)
	go guard(cmd.Process.Pid, e.MemoryMB, 250*time.Millisecond, done, func(mb int) {
		tooBig <- mb
		_ = killGroup(cmd.Process.Pid)
	})
	err = cmd.Wait()
	close(done)
	stdout, stderr = outBuf.String(), errBuf.String()
	select {
	case mb := <-tooBig:
		return stdout, stderr, 1, fmt.Sprintf("Lean was using %.1f GB of memory, so I stopped it. Look for a computation that never ends or grows without limit.", float64(mb)/1024)
	default:
	}
	if ctx.Err() != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return stdout, stderr, 1, fmt.Sprintf("Lean was still working after %s, so I stopped it. Look for a loop, or a tactic with too much to search.", e.Timeout)
		}
		return stdout, stderr, 1, "cancelled"
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return stdout, stderr, exit.ExitCode(), ""
	}
	if err != nil {
		return stdout, stderr, 1, err.Error()
	}
	return stdout, stderr, 0, ""
}
