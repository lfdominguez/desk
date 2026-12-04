package infra

import (
	"bufio"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/lfdominguez/desk/internal/testwait"
)

// TestACPPipe: desk acp pipes the editor's lines to desk's socket and back,
// skipping a dead desk's socket.
func TestACPPipe(t *testing.T) {
	noUnix(t)
	runtimeA(t)
	if code := ACPMain(strings.NewReader(""), io.Discard, io.Discard); code != 1 {
		t.Errorf("no desk: exit %d", code)
	}
	sock, err := ServeACP(func(rw io.ReadWriteCloser) {
		defer rw.Close()
		s := bufio.NewScanner(rw)
		for s.Scan() {
			rw.Write([]byte("echo " + s.Text() + "\n"))
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Dir(sock) != acpDir() {
		t.Errorf("socket %s outside %s", sock, acpDir())
	}
	// a dead desk's socket, tried first ("1" sorts before any live pid's)
	dead := filepath.Join(acpDir(), "1.sock")
	ln, err := net.Listen("unix", dead)
	if err != nil {
		t.Fatal(err)
	}
	ln.(*net.UnixListener).SetUnlinkOnClose(false)
	ln.Close()
	var out, errs strings.Builder
	if code := ACPMain(strings.NewReader("a\nb\n"), &out, &errs); code != 0 || out.String() != "echo a\necho b\n" {
		t.Errorf("exit %d, out %q, errs %q", code, out.String(), errs.String())
	}
	if _, err := os.Stat(dead); !os.IsNotExist(err) {
		t.Error("the dead desk's socket stayed")
	}
}

// TestACPRefusesDesksClaudes: a Claude desk started can't drive cards
// through the editors' socket.
func TestACPRefusesDesksClaudes(t *testing.T) {
	linuxOnly(t)
	runtimeA(t)
	ownAs(t, os.Getpid(), Owner{Card: "c1"})
	served := make(chan bool, 1)
	sock, err := ServeACP(func(rw io.ReadWriteCloser) { served <- true; rw.Close() })
	if err != nil {
		t.Fatal(err)
	}
	c, err := net.Dial("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.SetReadDeadline(time.Now().Add(testwait.Long))
	if n, err := c.Read(make([]byte, 1)); n != 0 || err == nil {
		t.Errorf("read %d, %v", n, err)
	}
	select {
	case <-served:
		t.Error("served a desk Claude")
	default:
	}
}

func TestACPDirFails(t *testing.T) {
	noUnix(t)
	d := runtimeA(t)
	os.MkdirAll(filepath.Join(d, "desk"), 0o700)
	os.WriteFile(filepath.Join(d, "desk", "acp"), nil, 0o600) // a file where its folder goes
	if _, err := ServeACP(func(io.ReadWriteCloser) {}); err == nil {
		t.Error("served without its folder")
	}
	t.Setenv("XDG_RUNTIME_DIR", filepath.Join(d, strings.Repeat("x", 120))) // past a socket path's limit
	if _, err := ServeACP(func(io.ReadWriteCloser) {}); err == nil {
		t.Error("served on a path too long to listen on")
	}
}
