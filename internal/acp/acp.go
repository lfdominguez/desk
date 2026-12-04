// Package acp speaks the Agent Client Protocol, v1 (agentclientprotocol.com):
// newline-delimited JSON-RPC 2.0, the agent's side of it. Zed (or any ACP
// client) runs `desk acp`, which pipes its stdio to desk's socket, where
// Serve answers it.
package acp

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"sync"
)

// Version is the protocol version desk speaks.
const Version = 1

// JSON-RPC and ACP error codes.
const (
	CodeParse          = -32700
	CodeInvalid        = -32600
	CodeNoMethod       = -32601
	CodeParams         = -32602
	CodeInternal       = -32603
	CodeNoResource     = -32002
	queueMax           = 4096     // messages a client may fall behind before it's dropped
	lineMax            = 64 << 20 // one message: a prompt with images
)

// Error is a JSON-RPC error a handler returns: its code goes to the client.
type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data,omitempty"`
}

func (e *Error) Error() string { return e.Message }

// Errorf is an Error with code.
func Errorf(code int, msg string) *Error { return &Error{Code: code, Message: msg} }

// Handler answers one request (or notification: its result is dropped).
// Each runs on its own goroutine, so one may wait (a prompt does, for the
// turn's end) while others come in.
type Handler func(ctx context.Context, c *Conn, method string, params json.RawMessage) (any, error)

// Conn is one client: what Serve reads from it, and Notify/Call to it.
type Conn struct {
	out    chan []byte
	done   chan struct{}
	once   sync.Once
	mu     sync.Mutex
	next   int64
	pend   map[int64]chan msg
	inited bool
}

type msg struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *Error          `json:"error,omitempty"`
}

// Serve answers the client on r/w until r ends; w is written by one
// goroutine, from a queue, so a slow client never blocks a caller of Notify
// (desk's UI goroutine): one that falls queueMax messages behind is dropped.
func Serve(r io.Reader, w io.Writer, h Handler) error {
	c := &Conn{out: make(chan []byte, queueMax), done: make(chan struct{}), pend: map[int64]chan msg{}}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	defer c.close()
	go func() {
		for {
			select {
			case b := <-c.out:
				if _, err := w.Write(b); err != nil {
					c.close()
					return
				}
			case <-c.done:
				return
			}
		}
	}()
	s := bufio.NewScanner(r)
	s.Buffer(make([]byte, 0, 64<<10), lineMax)
	for s.Scan() {
		var m msg
		if err := json.Unmarshal(s.Bytes(), &m); err != nil {
			c.send(msg{ID: json.RawMessage("null"), Error: Errorf(CodeParse, err.Error())})
			continue
		}
		if m.Method == "" { // a response to a Call
			var id int64
			json.Unmarshal(m.ID, &id)
			c.mu.Lock()
			ch := c.pend[id]
			delete(c.pend, id)
			c.mu.Unlock()
			if ch != nil {
				ch <- m
			}
			continue
		}
		c.mu.Lock()
		ok := c.inited || m.Method == "initialize"
		c.inited = ok
		c.mu.Unlock()
		if !ok {
			if m.ID != nil {
				c.send(msg{ID: m.ID, Error: Errorf(CodeInvalid, "initialize first")})
			}
			continue
		}
		go func() {
			res, err := h(ctx, c, m.Method, m.Params)
			if m.ID == nil { // a notification
				return
			}
			out := msg{ID: m.ID}
			if err != nil {
				var e *Error
				if !errors.As(err, &e) {
					e = Errorf(CodeInternal, err.Error())
				}
				out.Error = e
			} else if out.Result, err = json.Marshal(res); err != nil {
				out.Result, out.Error = nil, Errorf(CodeInternal, err.Error())
			}
			c.send(out)
		}()
	}
	return s.Err()
}

func (c *Conn) close() { c.once.Do(func() { close(c.done) }) }

// Done is closed once the client is gone.
func (c *Conn) Done() <-chan struct{} { return c.done }

func (c *Conn) send(m msg) error {
	m.JSONRPC = "2.0"
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	select {
	case <-c.done:
		return io.ErrClosedPipe
	default:
	}
	select {
	case c.out <- append(b, '\n'):
		return nil
	default:
		c.close()
		return errors.New("acp: client too slow, dropped")
	}
}

// Notify sends a notification; it never blocks.
func (c *Conn) Notify(method string, params any) error {
	p, err := json.Marshal(params)
	if err != nil {
		return err
	}
	return c.send(msg{Method: method, Params: p})
}

// Call asks the client and waits for its answer into out, until ctx ends
// or the client goes.
func (c *Conn) Call(ctx context.Context, method string, params, out any) error {
	p, err := json.Marshal(params)
	if err != nil {
		return err
	}
	ch := make(chan msg, 1)
	c.mu.Lock()
	c.next++
	id := c.next
	c.pend[id] = ch
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		delete(c.pend, id)
		c.mu.Unlock()
	}()
	idj, _ := json.Marshal(id)
	if err := c.send(msg{ID: idj, Method: method, Params: p}); err != nil {
		return err
	}
	select {
	case m := <-ch:
		if m.Error != nil {
			return m.Error
		}
		return json.Unmarshal(m.Result, out)
	case <-ctx.Done():
		return ctx.Err()
	case <-c.done:
		return io.ErrClosedPipe
	}
}
