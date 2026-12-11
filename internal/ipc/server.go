package ipc

import (
	"context"
	"log/slog"
	"net"
	"os"
	"sync"
	"time"

	"clonecmdr/internal/model"
)

// ServerHandlers are called from connection goroutines.
type ServerHandlers struct {
	Show func() // a later start of the exe asked to show the UI
	Quit func() // the UI confirmed quitting; the service shuts down, closes the listener, then calls Exit
}

// Server serves the UI process; at most one UI is connected at a time.
type Server struct {
	ln        net.Listener
	pairs     *model.PairStore
	runs      *model.RunService
	scheduler *model.Scheduler
	h         ServerHandlers

	mu             sync.Mutex
	ui             *conn // nil when no UI is connected
	reloadErr      string
	pendingConfirm int            // active runs to confirm once a UI connects; 0 = none
	pendingUpdate  *model.Release // update to offer once a UI connects
}

func NewServer(ln net.Listener, pairs *model.PairStore, runs *model.RunService, scheduler *model.Scheduler, h ServerHandlers) *Server {
	s := &Server{ln: ln, pairs: pairs, runs: runs, scheduler: scheduler, h: h}
	runs.OnChange(func(e model.RunEvent) {
		s.broadcastState()
		s.sendUI(TypeRunEvent, RunEvent{PairID: e.PairID, Trigger: e.Trigger, Running: e.Running, Err: NewRunError(e.Err)})
	})
	return s
}

// Listen opens the instance socket; a socket file left by a crashed service would block Listen.
func Listen(path string) (net.Listener, error) {
	_ = os.Remove(path)
	return net.Listen("unix", path)
}

// SendShow asks a running service to show its UI; it fails when no service is listening.
func SendShow(path string) error {
	c, err := net.Dial("unix", path)
	if err != nil {
		return err
	}
	defer c.Close()
	return newConn(c).send(TypeShow, 0, nil)
}

// StartScheduler starts scheduling and keeps the error for the UI.
func (s *Server) StartScheduler() error {
	err := s.scheduler.Start()
	s.setReloadErr(err)
	return err
}

// Serve accepts connections until the listener is closed.
func (s *Server) Serve() {
	for {
		c, err := s.ln.Accept()
		if err != nil {
			return
		}
		go s.handle(newConn(c))
	}
}

// Close stops accepting connections; a connected UI stays connected until Exit.
func (s *Server) Close() error {
	return s.ln.Close()
}

// UIConnected reports whether a UI process is connected.
func (s *Server) UIConnected() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ui != nil
}

// ShowUI asks the connected UI to raise its window and reports whether one is connected.
func (s *Server) ShowUI() bool {
	return s.sendUI(TypeShow, nil)
}

// ConfirmQuit asks the UI to confirm cancelling active runs; without a UI it is sent once one connects.
func (s *Server) ConfirmQuit(active int) {
	s.mu.Lock()
	ui := s.ui
	if ui == nil {
		s.pendingConfirm = active
	}
	s.mu.Unlock()
	if ui != nil {
		_ = ui.send(TypeConfirmQuit, 0, ConfirmQuit{Active: active})
	}
}

// OfferUpdate offers r to the UI once; without a UI it is sent once one connects.
func (s *Server) OfferUpdate(r model.Release) {
	s.mu.Lock()
	ui := s.ui
	if ui == nil {
		s.pendingUpdate = &r
	}
	s.mu.Unlock()
	if ui != nil {
		_ = ui.send(TypeUpdate, 0, r)
	}
}

// Exit tells the connected UI to quit.
func (s *Server) Exit() {
	s.sendUI(TypeExit, nil)
}

func (s *Server) handle(c *conn) {
	defer c.close()
	msg, err := c.receive()
	if err != nil {
		return
	}
	switch msg.Type {
	case TypeShow:
		s.h.Show()
		return
	case TypeHello:
	default:
		slog.Warn("ipc: unexpected first message", "type", msg.Type)
		return
	}

	st := s.state()
	s.mu.Lock()
	if s.ui != nil {
		// a newer UI replaces a stale one
		s.ui.close()
	}
	s.ui = c
	// sent under the lock, so no other message reaches the UI before its first state
	_ = c.send(TypeState, 0, st)
	if s.pendingConfirm > 0 {
		_ = c.send(TypeConfirmQuit, 0, ConfirmQuit{Active: s.pendingConfirm})
		s.pendingConfirm = 0
	}
	if s.pendingUpdate != nil {
		_ = c.send(TypeUpdate, 0, *s.pendingUpdate)
		s.pendingUpdate = nil
	}
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		if s.ui == c {
			s.ui = nil
		}
		s.mu.Unlock()
	}()

	for {
		msg, err := c.receive()
		if err != nil {
			return
		}
		s.dispatch(c, msg)
	}
}

func (s *Server) dispatch(c *conn, msg Message) {
	switch msg.Type {
	case TypeRun:
		req, err := decode[RunRequest](msg)
		if err != nil {
			_ = c.send(TypeResult, msg.ID, Result{Err: NewRunError(err)})
			return
		}
		go func() {
			err := s.runs.Run(context.Background(), req.PairID, req.Trigger, outputWriter{c, msg.ID})
			_ = c.send(TypeResult, msg.ID, Result{Err: NewRunError(err)})
		}()
	case TypeRunDraft:
		req, err := decode[RunDraftRequest](msg)
		if err != nil {
			_ = c.send(TypeResult, msg.ID, Result{Err: NewRunError(err)})
			return
		}
		go func() {
			err := s.runs.RunDraft(context.Background(), req.Pair, outputWriter{c, msg.ID})
			_ = c.send(TypeResult, msg.ID, Result{Err: NewRunError(err)})
		}()
	case TypeReload:
		err := s.scheduler.Reload()
		s.setReloadErr(err)
		s.broadcastState()
		_ = c.send(TypeResult, msg.ID, Result{Err: NewRunError(err)})
	case TypeQuit:
		go s.h.Quit()
	default:
		slog.Warn("ipc: unknown message", "type", msg.Type)
	}
}

func (s *Server) setReloadErr(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.reloadErr = ""
	if err != nil {
		s.reloadErr = err.Error()
	}
}

func (s *Server) state() State {
	s.mu.Lock()
	st := State{Next: map[string]time.Time{}, ReloadErr: s.reloadErr}
	s.mu.Unlock()
	pairs, err := s.pairs.List()
	if err != nil {
		slog.Error("ipc: could not list pairs for state", "err", err)
	}
	for _, p := range pairs {
		if s.runs.IsRunning(p.ID) {
			st.Running = append(st.Running, p.ID)
		}
		if next, ok := s.scheduler.Next(p.ID); ok {
			st.Next[p.ID] = next
		}
	}
	return st
}

func (s *Server) broadcastState() {
	s.sendUI(TypeState, s.state())
}

// sendUI sends to the connected UI and reports whether one is connected.
func (s *Server) sendUI(typ string, payload any) bool {
	s.mu.Lock()
	ui := s.ui
	s.mu.Unlock()
	if ui == nil {
		return false
	}
	_ = ui.send(typ, 0, payload)
	return true
}

// outputWriter streams run output to the requesting UI. It never fails, since an error
// would stop io.MultiWriter from also writing the run log.
type outputWriter struct {
	c  *conn
	id int64
}

func (w outputWriter) Write(b []byte) (int, error) {
	_ = w.c.send(TypeOutput, w.id, Output{Data: string(b)})
	return len(b), nil
}
