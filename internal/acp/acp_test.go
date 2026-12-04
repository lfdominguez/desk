package acp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/lfdominguez/desk/internal/testwait"
)

// peer is the client's end of a Serve: lines it writes, messages it reads.
type peer struct {
	t   *testing.T
	w   *io.PipeWriter
	in  chan map[string]any
	end chan error
}

func serve(t *testing.T, h Handler) *peer {
	cr, sw := io.Pipe() // server → client
	sr, cw := io.Pipe() // client → server
	p := &peer{t: t, w: cw, in: make(chan map[string]any, 100), end: make(chan error, 1)}
	go func() { p.end <- Serve(sr, sw, h); sw.Close() }()
	go func() {
		s := bufio.NewScanner(cr)
		for s.Scan() {
			var m map[string]any
			json.Unmarshal(s.Bytes(), &m)
			p.in <- m
		}
		close(p.in)
	}()
	t.Cleanup(func() { cw.Close() })
	return p
}

func (p *peer) send(line string) { p.w.Write([]byte(line + "\n")) }

func (p *peer) next() map[string]any {
	p.t.Helper()
	select {
	case m := <-p.in:
		return m
	case <-time.After(testwait.Long):
		p.t.Fatal("no message")
		return nil
	}
}

func TestServeAnswers(t *testing.T) {
	p := serve(t, func(_ context.Context, _ *Conn, method string, params json.RawMessage) (any, error) {
		switch method {
		case "initialize":
			return map[string]int{"protocolVersion": Version}, nil
		case "fail":
			return nil, &Error{Code: CodeNoResource, Message: "gone", Data: "x"}
		case "plain":
			return nil, errors.New("boom")
		case "chan":
			return make(chan int), nil // can't be JSON
		}
		return string(params), nil
	})
	p.send(`{"jsonrpc":"2.0","id":1,"method":"echo"}`)
	if m := p.next(); m["error"].(map[string]any)["code"] != float64(CodeInvalid) {
		t.Errorf("before initialize: %v", m)
	}
	p.send(`{"jsonrpc":"2.0","method":"echo"}`) // a notification before it: dropped quietly
	p.send(`{"jsonrpc":"2.0","id":2,"method":"initialize","params":{}}`)
	if m := p.next(); m["id"] != float64(2) || m["result"].(map[string]any)["protocolVersion"] != float64(1) || m["jsonrpc"] != "2.0" {
		t.Errorf("initialize: %v", m)
	}
	p.send(`not json`)
	if m := p.next(); m["error"].(map[string]any)["code"] != float64(CodeParse) {
		t.Errorf("parse: %v", m)
	}
	for _, c := range []struct {
		method string
		code   int
	}{{"fail", CodeNoResource}, {"plain", CodeInternal}, {"chan", CodeInternal}} {
		p.send(`{"jsonrpc":"2.0","id":"x","method":"` + c.method + `"}`)
		m := p.next()
		if e := m["error"].(map[string]any); e["code"] != float64(c.code) || m["id"] != "x" {
			t.Errorf("%s: %v", c.method, m)
		}
		if _, ok := m["result"]; ok {
			t.Errorf("%s: a result beside the error: %v", c.method, m)
		}
	}
	p.send(`{"jsonrpc":"2.0","method":"echo","params":{"a":1}}`) // a notification: no answer
	p.send(`{"jsonrpc":"2.0","id":3,"method":"echo","params":{"a":1}}`)
	if m := p.next(); m["id"] != float64(3) || m["result"] != `{"a":1}` {
		t.Errorf("echo: %v", m)
	}
	p.send(`{"jsonrpc":"2.0","id":99,"result":{}}`) // an answer to nothing asked
	p.w.Close()
	select {
	case err := <-p.end:
		if err != nil {
			t.Error(err)
		}
	case <-time.After(testwait.Long):
		t.Fatal("Serve didn't end with its input")
	}
}

func TestCallAndNotify(t *testing.T) {
	conns := make(chan *Conn, 1)
	p := serve(t, func(_ context.Context, c *Conn, method string, _ json.RawMessage) (any, error) {
		conns <- c
		return nil, nil
	})
	p.send(`{"jsonrpc":"2.0","method":"initialize"}`)
	c := <-conns
	if err := c.Notify("session/update", map[string]string{"a": "b"}); err != nil {
		t.Fatal(err)
	}
	if m := p.next(); m["method"] != "session/update" || m["params"].(map[string]any)["a"] != "b" || m["id"] != nil {
		t.Errorf("notify: %v", m)
	}
	if c.Notify("x", make(chan int)) == nil || c.Call(context.Background(), "x", make(chan int), nil) == nil {
		t.Error("params that aren't JSON went")
	}
	got := make(chan error, 2)
	var out struct{ OK bool }
	go func() { got <- c.Call(context.Background(), "ask", nil, &out) }()
	m := p.next()
	id, _ := json.Marshal(m["id"])
	p.send(`{"jsonrpc":"2.0","id":` + string(id) + `,"result":{"ok":true}}`)
	if err := <-got; err != nil || !out.OK {
		t.Errorf("call: %v %+v", err, out)
	}
	go func() { got <- c.Call(context.Background(), "ask", nil, &out) }()
	m = p.next()
	id, _ = json.Marshal(m["id"])
	p.send(`{"jsonrpc":"2.0","id":` + string(id) + `,"error":{"code":-32603,"message":"no"}}`)
	if err := <-got; err == nil || err.Error() != "no" {
		t.Errorf("call error: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	go func() { got <- c.Call(ctx, "ask", nil, &out) }()
	p.next()
	cancel()
	if err := <-got; !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled call: %v", err)
	}
	go func() { got <- c.Call(context.Background(), "ask", nil, &out) }()
	p.next()
	p.w.Close() // the client goes while one waits
	if err := <-got; !errors.Is(err, io.ErrClosedPipe) {
		t.Errorf("call to a gone client: %v", err)
	}
	<-c.Done()
	if c.Notify("x", nil) == nil || c.Call(context.Background(), "x", nil, nil) == nil {
		t.Error("sent to a gone client")
	}
}

// TestSlowClient: a client that stops reading is dropped, never blocking Notify.
func TestSlowClient(t *testing.T) {
	sr, cw := io.Pipe()
	_, sw := io.Pipe() // nobody reads
	conns := make(chan *Conn, 1)
	go Serve(sr, sw, func(_ context.Context, c *Conn, _ string, _ json.RawMessage) (any, error) { conns <- c; return nil, nil })
	cw.Write([]byte(`{"jsonrpc":"2.0","method":"initialize"}` + "\n"))
	c := <-conns
	var err error
	for i := 0; i <= queueMax+1 && err == nil; i++ {
		err = c.Notify("x", nil)
	}
	if err == nil || !strings.Contains(err.Error(), "slow") {
		t.Errorf("never dropped: %v", err)
	}
	<-c.Done()
	cw.Close()
}

// TestWriteFails: a client whose end breaks ends the conn.
func TestWriteFails(t *testing.T) {
	sr, cw := io.Pipe()
	cr, sw := io.Pipe()
	cr.Close() // writes fail
	conns := make(chan *Conn, 1)
	go Serve(sr, sw, func(_ context.Context, c *Conn, _ string, _ json.RawMessage) (any, error) { conns <- c; return nil, nil })
	cw.Write([]byte(`{"jsonrpc":"2.0","method":"initialize"}` + "\n"))
	c := <-conns
	c.Notify("x", nil)
	select {
	case <-c.Done():
	case <-time.After(testwait.Long):
		t.Fatal("a failed write left it open")
	}
	cw.Close()
}

func TestErrorf(t *testing.T) {
	if e := Errorf(CodeParams, "bad"); e.Error() != "bad" || e.Code != CodeParams {
		t.Errorf("%+v", e)
	}
}
