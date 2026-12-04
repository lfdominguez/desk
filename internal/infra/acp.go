package infra

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"syscall"
)

// acpDir holds the running desks' ACP sockets, one per desk: <pid>.sock.
func acpDir() string { return filepath.Join(runtimeDir(), "acp") }

// ServeACP listens for `desk acp` (an editor's agent) and hands each
// connection to serve, which owns it. A Claude desk started is refused: the
// socket drives cards as the user, past what a card's own tools allow.
func ServeACP(serve func(io.ReadWriteCloser)) (string, error) {
	dir := acpDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	sock := filepath.Join(dir, fmt.Sprintf("%d.sock", os.Getpid()))
	os.Remove(sock)
	ln, err := net.Listen("unix", sock)
	if err != nil {
		return "", err
	}
	go func() {
		for {
			conn, err := ln.Accept()
			if err != nil {
				return
			}
			if _, owned, _ := whose(conn); owned {
				conn.Close()
				continue
			}
			go serve(conn)
		}
	}()
	return sock, nil
}

// ACPMain is `desk acp`: an editor runs it as its agent, and it pipes the
// editor's stdio to the running desk's ACP socket.
// ponytail: the first live socket, not the newest: the board lock keeps one
// desk per board; sort by mtime if desks on several boards share a runtime dir.
func ACPMain(in io.Reader, out, errs io.Writer) int {
	socks, _ := filepath.Glob(filepath.Join(acpDir(), "*.sock"))
	for _, s := range socks {
		c, err := net.Dial("unix", s)
		if errors.Is(err, syscall.ECONNREFUSED) {
			os.Remove(s) // left by a desk that died
		}
		if err != nil {
			continue
		}
		go func() {
			io.Copy(c, in)
			if u, ok := c.(*net.UnixConn); ok {
				u.CloseWrite() // the editor is gone: desk sees the end
			}
		}()
		io.Copy(out, c)
		c.Close()
		return 0
	}
	fmt.Fprintln(errs, "desk acp: desk is not running; start desk, then open the agent again")
	return 1
}
