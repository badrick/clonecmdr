package ipc

import (
	"context"
	"errors"
	"io"
	"net"
	"os"
	"slices"
	"sync"
	"time"

	"clonecmdr/internal/model"
)

// shutdownTimeout bounds Shutdown; the service itself waits at most ~5 s for runs to end.
const shutdownTimeout = 10 * time.Second

var errConnectionLost = errors.New("connection to the clonecmdr service lost")

// Client is the UI side of the connection; it implements presenter.Backend.
// Run listeners are called on the read goroutine and must not wait for replies from the service.
type Client struct {
	c      *conn
	exited chan struct{} // closed on exit or when the connection is lost

	mu             sync.Mutex
	nextID         int64
	calls          map[int64]*call
	state          State
	listeners      []model.RunListener
	onShow         func()
	onConfirmQuit  func(active int)
	onUpdate       func(model.Release)
	onClosed       func()
	pendingConfirm int
	pendingUpdate  *model.Release
	unsavedDrafts  int // dry-runs of unsaved pairs; they send no run events, so state does not count them
	quitting       bool
	closed         bool
}

type call struct {
	live io.Writer // nil for calls without output
	done chan *RunError
}

// Dial connects to the service, registers as UI and waits for the first state.
func Dial(path string) (*Client, error) {
	nc, err := net.Dial("unix", path)
	if err != nil {
		return nil, err
	}
	c := &Client{c: newConn(nc), exited: make(chan struct{}), calls: map[int64]*call{}}
	if err := c.c.send(TypeHello, 0, Hello{PID: os.Getpid()}); err != nil {
		nc.Close()
		return nil, err
	}
	msg, err := c.c.receive()
	if err == nil && msg.Type != TypeState {
		err = errors.New("ipc: expected state, got " + msg.Type)
	}
	if err == nil {
		c.state, err = decode[State](msg)
	}
	if err != nil {
		nc.Close()
		return nil, err
	}
	go c.read()
	return c, nil
}

// OnShow registers the handler for the service asking to raise the window.
func (c *Client) OnShow(f func()) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.onShow = f
}

// OnConfirmQuit registers the handler for a tray Quit with active runs; a request that
// arrived before registration is delivered asynchronously, like every other callback.
func (c *Client) OnConfirmQuit(f func(active int)) {
	c.mu.Lock()
	c.onConfirmQuit = f
	pending := c.pendingConfirm
	c.pendingConfirm = 0
	c.mu.Unlock()
	if pending > 0 {
		go f(pending)
	}
}

// OnUpdate registers the handler for an update found by the service; an offer that
// arrived before registration is delivered asynchronously.
func (c *Client) OnUpdate(f func(model.Release)) {
	c.mu.Lock()
	c.onUpdate = f
	pending := c.pendingUpdate
	c.pendingUpdate = nil
	c.mu.Unlock()
	if pending != nil {
		go f(*pending)
	}
}

// OnClosed registers the handler called once the service sent exit or the connection was lost,
// unless this client asked for it with Shutdown; if that already happened, it is called asynchronously.
func (c *Client) OnClosed(f func()) {
	c.mu.Lock()
	c.onClosed = f
	missed := c.closed && !c.quitting
	c.mu.Unlock()
	if missed {
		go f()
	}
}

func (c *Client) Start() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.state.ReloadErr != "" {
		return errors.New(c.state.ReloadErr)
	}
	return nil
}

// Run runs a saved pair in the service; ctx is unused, runs are only cancelled by quitting.
func (c *Client) Run(_ context.Context, pairID string, trigger model.Trigger, live io.Writer) error {
	return c.request(TypeRun, RunRequest{PairID: pairID, Trigger: trigger}, live)
}

// RunDraft dry-runs an unsaved pair in the service; ctx is unused.
func (c *Client) RunDraft(_ context.Context, p model.Pair, live io.Writer) error {
	if p.ID == "" {
		c.mu.Lock()
		c.unsavedDrafts++
		c.mu.Unlock()
		defer func() {
			c.mu.Lock()
			c.unsavedDrafts--
			c.mu.Unlock()
		}()
	}
	return c.request(TypeRunDraft, RunDraftRequest{Pair: p}, live)
}

func (c *Client) IsRunning(pairID string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return slices.Contains(c.state.Running, pairID)
}

func (c *Client) Active() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.state.Running) + c.unsavedDrafts
}

func (c *Client) OnChange(fn model.RunListener) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.listeners = append(c.listeners, fn)
}

func (c *Client) Reload() error {
	return c.request(TypeReload, nil, nil)
}

func (c *Client) Next(pairID string) (time.Time, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	next, ok := c.state.Next[pairID]
	return next, ok
}

// Shutdown asks the service to quit and waits until it confirmed with exit.
func (c *Client) Shutdown() {
	c.mu.Lock()
	c.quitting = true
	c.mu.Unlock()
	if err := c.c.send(TypeQuit, 0, nil); err != nil {
		return
	}
	select {
	case <-c.exited:
	case <-time.After(shutdownTimeout):
	}
}

func (c *Client) request(typ string, payload any, live io.Writer) error {
	cl := &call{live: live, done: make(chan *RunError, 1)}
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return errConnectionLost
	}
	c.nextID++
	id := c.nextID
	c.calls[id] = cl
	c.mu.Unlock()
	if err := c.c.send(typ, id, payload); err != nil {
		c.mu.Lock()
		delete(c.calls, id)
		c.mu.Unlock()
		return err
	}
	return (<-cl.done).Err()
}

func (c *Client) read() {
	for {
		msg, err := c.c.receive()
		if err != nil {
			c.shutdown()
			return
		}
		if msg.Type == TypeExit {
			c.shutdown()
			return
		}
		c.dispatch(msg)
	}
}

func (c *Client) dispatch(msg Message) {
	switch msg.Type {
	case TypeState:
		if st, err := decode[State](msg); err == nil {
			c.mu.Lock()
			c.state = st
			c.mu.Unlock()
		}
	case TypeRunEvent:
		e, err := decode[RunEvent](msg)
		if err != nil {
			return
		}
		c.mu.Lock()
		listeners := slices.Clone(c.listeners)
		c.mu.Unlock()
		for _, fn := range listeners {
			fn(model.RunEvent{PairID: e.PairID, Trigger: e.Trigger, Running: e.Running, Err: e.Err.Err()})
		}
	case TypeOutput:
		out, err := decode[Output](msg)
		if err != nil {
			return
		}
		c.mu.Lock()
		cl := c.calls[msg.ID]
		c.mu.Unlock()
		if cl != nil && cl.live != nil {
			_, _ = cl.live.Write([]byte(out.Data))
		}
	case TypeResult:
		res, err := decode[Result](msg)
		if err != nil {
			res.Err = NewRunError(err)
		}
		c.mu.Lock()
		cl := c.calls[msg.ID]
		delete(c.calls, msg.ID)
		c.mu.Unlock()
		if cl != nil {
			cl.done <- res.Err
		}
	case TypeShow:
		c.mu.Lock()
		f := c.onShow
		c.mu.Unlock()
		if f != nil {
			f()
		}
	case TypeConfirmQuit:
		q, err := decode[ConfirmQuit](msg)
		if err != nil {
			return
		}
		c.mu.Lock()
		f := c.onConfirmQuit
		if f == nil {
			c.pendingConfirm = q.Active
		}
		c.mu.Unlock()
		if f != nil {
			f(q.Active)
		}
	case TypeUpdate:
		r, err := decode[model.Release](msg)
		if err != nil {
			return
		}
		c.mu.Lock()
		f := c.onUpdate
		if f == nil {
			c.pendingUpdate = &r
		}
		c.mu.Unlock()
		if f != nil {
			f(r)
		}
	}
}

// shutdown fails pending calls and reports the end of the connection once.
func (c *Client) shutdown() {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return
	}
	c.closed = true
	calls := c.calls
	c.calls = map[int64]*call{}
	onClosed := c.onClosed
	if c.quitting {
		// the caller of Shutdown exits the app itself
		onClosed = nil
	}
	c.mu.Unlock()
	for _, cl := range calls {
		cl.done <- NewRunError(errConnectionLost)
	}
	close(c.exited)
	c.c.close()
	if onClosed != nil {
		onClosed()
	}
}
