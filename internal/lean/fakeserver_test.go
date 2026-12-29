package lean

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"
)

// TestMain lets the test binary stand in for a misbehaving language server.
func TestMain(m *testing.M) {
	if mode := os.Getenv("VOYAGE_FAKE_SERVER"); mode != "" {
		fakeServer(mode)
		return
	}
	os.Exit(m.Run())
}

func fakeServer(mode string) {
	in := bufio.NewReader(os.Stdin)
	send := func(s string) { fmt.Printf("Content-Length: %d\r\n\r\n%s", len(s), s) }
	for {
		m, err := readMessage(in)
		if err != nil {
			return
		}
		switch m.Method {
		case "initialize":
			if mode == "mute" {
				time.Sleep(time.Hour)
			}
			// Lean's own requests may use any id, even one that looks like ours.
			send(`{"jsonrpc":"2.0","id":1,"method":"client/registerCapability","params":{}}`)
			send(`{"jsonrpc":"2.0","id":"voyage-1","method":"workspace/inlayHint/refresh"}`)
			send(fmt.Sprintf(`{"jsonrpc":"2.0","id":%s,"result":{"capabilities":{}}}`, m.ID))
		case "textDocument/didOpen", "textDocument/didChange":
			var p struct {
				TextDocument struct {
					URI     string
					Version int
				}
			}
			_ = json.Unmarshal(m.Params, &p)
			diag := `{"jsonrpc":"2.0","method":"textDocument/publishDiagnostics","params":{"uri":%q,"version":%d,"diagnostics":[{"range":{"start":{"line":0,"character":3},"end":{"line":0,"character":4}},"severity":1,"message":"v%d"}]}}`
			if p.TextDocument.Version > 1 {
				send(fmt.Sprintf(diag, p.TextDocument.URI, p.TextDocument.Version-1, p.TextDocument.Version-1)) // late news
			}
			send(fmt.Sprintf(diag, p.TextDocument.URI, p.TextDocument.Version, p.TextDocument.Version))
		case "$/lean/plainGoal":
			switch mode {
			case "crash":
				os.Exit(3)
			case "stale":
				send(fmt.Sprintf(`{"jsonrpc":"2.0","id":%s,"error":{"code":-32801,"message":"modified"}}`, m.ID))
			case "slow":
				// Never answers; the client must give up when asked to.
			default:
				send(fmt.Sprintf(`{"jsonrpc":"2.0","id":%s,"result":{"goals":["h : p\n⊢ q"]}}`, m.ID))
			}
		}
	}
}

func startFake(t *testing.T, mode string) (*Server, error) {
	t.Helper()
	cmd := exec.Command(os.Args[0])
	cmd.Env = append(os.Environ(), "VOYAGE_FAKE_SERVER="+mode)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	s, err := start(ctx, cmd, 100000)
	if err == nil {
		t.Cleanup(s.Close)
	}
	return s, err
}

func next[E Event](t *testing.T, s *Server) E {
	t.Helper()
	for limit := time.After(5 * time.Second); ; {
		select {
		case ev, ok := <-s.Events():
			if !ok {
				t.Fatal("events ended early")
			}
			if e, ok := ev.(E); ok {
				return e
			}
		case <-limit:
			t.Fatalf("no %T in time", *new(E))
		}
	}
}

func TestServerIgnoresColumnsOfOldText(t *testing.T) {
	s, err := startFake(t, "ok")
	if err != nil {
		t.Fatal(err)
	}
	// 𝒞 is one character but two UTF-16 units, so unit 3 is character 2.
	if _, err := s.Open("a", "𝒞xyz"); err != nil {
		t.Fatal(err)
	}
	d := next[Diagnosed](t, s)
	if d.Items[0].Start != (Pos{0, 2}) || d.Items[0].Message != "v1" {
		t.Fatalf("got %+v", d)
	}
	_ = s.Change("abcdef")
	if d = next[Diagnosed](t, s); d.Version != 2 || d.Items[0].Message != "v2" {
		t.Fatalf("news about old text got through: %+v", d)
	}
	g, err := s.Goal(context.Background(), Pos{0, 0})
	if err != nil || !g.InProof || g.Goals[0].Target != "q" {
		t.Fatalf("%+v %v", g, err)
	}
}

func TestServerCrashIsReported(t *testing.T) {
	s, err := startFake(t, "crash")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = s.Open("a", "x")
	if _, err := s.Goal(context.Background(), Pos{}); err == nil {
		t.Fatal("a crash must fail the request")
	}
	if e := next[Exited](t, s); e.Err == nil || !strings.Contains(e.Err.Error(), "unexpectedly") {
		t.Fatalf("got %v", e.Err)
	}
}

func TestServerStaleSlowAndMute(t *testing.T) {
	s, err := startFake(t, "stale")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = s.Open("a", "x")
	if _, err := s.Goal(context.Background(), Pos{}); err != ErrStale {
		t.Fatalf("got %v", err)
	}
	s, err = startFake(t, "slow")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = s.Open("a", "x")
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := s.Goal(ctx, Pos{}); err != context.DeadlineExceeded {
		t.Fatalf("got %v", err)
	}
	if _, err := startFake(t, "mute"); err == nil {
		t.Fatal("a server that never answers must not count as started")
	}
}

func TestCloseIsQuiet(t *testing.T) {
	s, err := startFake(t, "ok")
	if err != nil {
		t.Fatal(err)
	}
	s.Close()
	if e := next[Exited](t, s); e.Err != nil {
		t.Fatalf("closing on purpose reported %v", e.Err)
	}
}
